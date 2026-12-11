package set

import (
	"encoding/hex"
	"fmt"
	"slices"

	yaml "gopkg.in/yaml.v3"
)

// ReliefPatch is a fixed-epoch sampled land patch. Its tangent grid and
// signed radial heights are in metres, independent of the world unit.
type ReliefPatch struct {
	name, body, material      string
	gridDigest                string
	radius, west, north, step float64
	across, down              int
	samples                   []float64
	frame                     *SurfaceFrame
}

// Name returns the authored patch identifier.
func (p ReliefPatch) Name() string { return p.name }

// Body names the body to which the patch is attached.
func (p ReliefPatch) Body() string { return p.body }

// Material names the surface material assigned to the patch.
func (p ReliefPatch) Material() string { return p.material }

// GridDigest returns the digest of the patch’s sample grid.
func (p ReliefPatch) GridDigest() string { return p.gridDigest }

// Radius returns the reference radius used by the local surface basis.
func (p ReliefPatch) Radius() float64 { return p.radius }

// Basis returns the checked body-relative frame by value.
func (p ReliefPatch) Basis() SurfaceFrame { return *p.frame }

// Grid returns the sample origin, dimensions and pitch in the patch plane.
func (p ReliefPatch) Grid() (west, north float64, across, down int, step float64) {
	return p.west, p.north, p.across, p.down, p.step
}

// Height looks up an elevation by zero-based grid column and row.
func (p ReliefPatch) Height(column, row int) float64 { return p.samples[row*p.across+column] }

// ReliefPatches returns a copy of the world’s authored patch list.
func (world World) ReliefPatches() []ReliefPatch { return slices.Clone(world.reliefPatches) }

// reliefPatches reads and checks the named relief patches in the world block.
func (reading reader) reliefPatches(_, block *yaml.Node) error {
	seen := make(map[string]bool)
	return reading.each(block, func(name, said *yaml.Node) error {
		patch := ReliefPatch{name: name.Value}
		var source string
		if err := reading.keys(said, map[string]step{
			"body":          reading.text(&patch.body),
			"material":      reading.text(&patch.material),
			"radius":        reading.number(&patch.radius, 100, farthest),
			"west":          reading.number(&patch.west, -farthest, farthest),
			"north":         reading.number(&patch.north, -farthest, farthest),
			"step":          reading.number(&patch.step, 1, farthest),
			"grid-sha256":   reading.text(&patch.gridDigest),
			"heights":       reading.reliefHeights(&patch),
			"surface-frame": reading.surfaceFrame(&patch.frame),
			"source":        reading.source(&source),
		}, nil); err != nil {
			return err
		}
		if err := reading.all(said, "a relief patch", "body", "material", "radius",
			"west", "north", "step", "heights", "grid-sha256", "surface-frame", "source"); err != nil {
			return err
		}
		digest, err := hex.DecodeString(patch.gridDigest)
		if err != nil || len(digest) != 32 {
			return reading.refuse(said, "relief grid-sha256 requires a SHA-256 hex digest")
		}
		if seen[patch.body] {
			return reading.refuse(said, "only one relief patch per body is supported")
		}
		seen[patch.body] = true
		reading.set.world.reliefPatches = append(reading.set.world.reliefPatches, patch)
		return nil
	})
}

// reliefHeights reads the height rows and checks that they form a rectangular grid.
func (reading reader) reliefHeights(into *ReliefPatch) step {
	return func(_, block *yaml.Node) error {
		if block.Kind != yaml.SequenceNode || len(block.Content) < 2 || len(block.Content) > 128 {
			return reading.refuse(block, "relief patch requires 2 to 128 height rows")
		}
		into.down = len(block.Content)
		for row, line := range block.Content {
			if line.Kind != yaml.SequenceNode || len(line.Content) < 2 || len(line.Content) > 128 ||
				(row != 0 && len(line.Content) != into.across) {
				return reading.refuse(line, "relief height rows require the same 2 to 128 samples")
			}
			into.across = len(line.Content)
			for _, cell := range line.Content {
				var value float64
				if err := reading.number(&value, -farthest, farthest)(cell, cell); err != nil {
					return fmt.Errorf("relief height: %w", err)
				}
				into.samples = append(into.samples, value)
			}
		}
		return nil
	}
}
