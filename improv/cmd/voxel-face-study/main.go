// Command voxel-face-study renders matched native and voxel-fitted bioform portraits.
package main

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/manufactory/bioforms/facesculpt"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/slayer/gpu"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/session/placement"
	"github.com/slayer-engine/slayer/trace"
)

type portrait struct {
	eye, aim    maths.Vec
	crop        maths.Box
	pitch, wide float64
	seed        int
}

// xyz constructs a point in the portrait study’s local coordinates.
func xyz(x, y, z float64) maths.Vec { return maths.V(x, y, z) }

var portraits = map[string]portrait{
	"walrus": {
		eye: xyz(2.99, .30, .34), aim: xyz(1.55, .075, .015), wide: 36, pitch: .007, seed: 17,
		crop: maths.NewBox(xyz(.66, -.94, -.73), xyz(2.23, .68, .77)),
	},
	"harbor-seal": {
		eye: xyz(1.43, .13, .23), aim: xyz(.73, .004, .01), wide: 28, pitch: .0035, seed: 407,
		crop: maths.NewBox(xyz(.03, -.36, -.49), xyz(1.00, .37, .51)),
	},
	"human": {
		eye: xyz(.19, 1.60, .52), aim: xyz(0, 1.55, 0), wide: 32, pitch: .00235, seed: 27,
		crop: maths.NewBox(xyz(-.30, 1.18, -.16), xyz(.30, 1.82, .21)),
	},
}

// main registers the portrait inspection and comparison draw commands.
func main() {
	cmd := pzm.New("voxel-face-study", "compare source and voxel-fitted portraits", "", "", "rowan", "")
	cmd.Verb("inspect", verb.NoShort, "report source parts", "inspect SUBJECT PROFILE", "Example_inspect",
		verb.NewFacts(verb.WritesNothing, verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light), inspect)
	cmd.Verb("draw", verb.NoShort, "render one portrait", "draw SUBJECT stock|voxel|sculpt PROFILE OUT WIDTH HEIGHT cpu|gpu", "Example_draw",
		verb.NewFacts(verb.WritesTo("one portrait"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light), draw)
	os.Exit(cmd.Run(os.Args[1:], os.Stdout, os.Stderr))
}

// subject builds the selected portrait and its source geometry.
func subject(name, profile string) (portrait, []thing.Thing, error) {
	p, ok := portraits[name]
	if !ok {
		return p, nil, fmt.Errorf("unknown portrait %q", name)
	}
	var kind manufacture.Kind
	var err error
	if name == "human" {
		kind, err = manufacture.KindNamed("adult-human-details")
	} else {
		raw, readErr := os.ReadFile(profile)
		if readErr != nil {
			return p, nil, readErr
		}
		book, readErr := manufacture.ReadPinnipedProfiles(profile, raw)
		if readErr != nil {
			return p, nil, readErr
		}
		if name == "walrus" {
			kind, err = book.NewPinniped("walrus", "lying")
		} else {
			kind, err = book.NewPinnipedStudy("harbor-seal", "detailed-wet")
		}
	}
	if err != nil {
		return p, nil, err
	}
	made, err := placement.Make(placement.Construction{Kind: kind, SceneSeed: uint64(p.seed), ObjectSeed: p.seed, Complexity: "quick"})
	if err != nil {
		return p, nil, err
	}
	parts, err := made.Things(maths.Local())
	return p, parts, err
}

// inspect reports the selected portrait’s source and fitted geometry.
func inspect(call pzm.Call) error {
	a := call.Args()
	if len(a) != 2 {
		return fmt.Errorf("supply subject and profile")
	}
	_, parts, err := subject(a[0], a[1])
	if err != nil {
		return err
	}
	for i, part := range parts {
		faces := 0
		if m, ok := part.Shape.(*shape.Mesh); ok {
			faces = len(m.Faces)
		}
		fmt.Fprintf(call.Out(), "%d %-28s %-27T eligible=%t triangles=%d box=%+.3f origin=%+.3f\n",
			i, part.Material.Name, part.Shape, eligible(part), faces, part.Shape.Bounds(), part.At(0).Origin)
	}
	return nil
}

// eligible selects surfaces that can participate in the voxel fitting comparison.
func eligible(part thing.Thing) bool {
	if part.Material == nil || part.Material.Through > 0 {
		return false
	}
	switch part.Material.Name {
	case "seal whisker", "vibrissae":
		return false
	}
	if _, ok := part.Shape.(shape.Hitter); !ok {
		return false
	}
	switch solid := part.Shape.(type) {
	case interface{ Closed() bool }:
		return solid.Closed()
	case shape.Sphere, *shape.Sphere:
		return true
	default:
		return false
	}
}

// remesh samples and fits a voxel surface for one eligible portrait part.
func remesh(part thing.Thing, p portrait) (shape.Shape, int, error) {
	if !eligible(part) {
		return nil, 0, nil
	}
	placement := part.At(0)
	source := part.Shape.Bounds()
	first := placement.In(p.crop.Min)
	low, high := first, first
	for i := 0; i < 8; i++ {
		corner := p.crop.Min
		if i&1 != 0 {
			corner.X = p.crop.Max.X
		}
		if i&2 != 0 {
			corner.Y = p.crop.Max.Y
		}
		if i&4 != 0 {
			corner.Z = p.crop.Max.Z
		}
		v := placement.In(corner)
		low = xyz(math.Min(low.X, v.X), math.Min(low.Y, v.Y), math.Min(low.Z, v.Z))
		high = xyz(math.Max(high.X, v.X), math.Max(high.Y, v.Y), math.Max(high.Z, v.Z))
	}
	low = xyz(math.Max(low.X, source.Min.X), math.Max(low.Y, source.Min.Y), math.Max(low.Z, source.Min.Z))
	high = xyz(math.Min(high.X, source.Max.X), math.Min(high.Y, source.Max.Y), math.Min(high.Z, source.Max.Z))
	extent := high.Sub(low)
	if extent.X <= 0 || extent.Y <= 0 || extent.Z <= 0 {
		return nil, 0, nil
	}
	pitch := p.pitch / placement.Scale
	nx, ny, nz := int(math.Ceil(extent.X/pitch))+2, int(math.Ceil(extent.Y/pitch))+2, int(math.Ceil(extent.Z/pitch))+2
	grid, err := voxel.New(xyz(float64(nx), float64(ny), float64(nz)), pitch)
	if err != nil {
		return nil, 0, err
	}
	centre := low.Add(high).Scale(.5)
	base := centre.Sub(grid.Dims().Scale(pitch * .5))
	hit := part.Shape.(shape.Hitter)
	rayStart := source.Min.Z - pitch
	far := source.Max.Z + pitch - rayStart
	filled := 0
	for y := 0; y < ny; y++ {
		for x := 0; x < nx; x++ {
			// Fixed subcell offsets avoid coincident edges without altering the lattice.
			ray := maths.NewRay(xyz(base.X+(float64(x)+.500017)*pitch, base.Y+(float64(y)+.500031)*pitch, rayStart), maths.ZAxis)
			near := 0.0
			for near < far {
				enter, ok := hit.Hit(ray, near, far)
				if !ok {
					break
				}
				exit, ok := hit.Hit(ray, enter+pitch*1e-6, far)
				if !ok {
					break
				}
				start := int(math.Ceil((rayStart+enter-base.Z)/pitch - .5))
				stop := int(math.Ceil((rayStart+exit-base.Z)/pitch - .5))
				for z := max(0, start); z < min(nz, stop); z++ {
					grid.Set(x, y, z, 1)
					filled++
				}
				near = exit + pitch*1e-6
			}
		}
	}
	if filled == 0 {
		return nil, 0, nil
	}
	skins, err := grid.FittedSurface(.9)
	if err != nil {
		return nil, 0, err
	}
	fitted := skins[0].Mesh.(*shape.Mesh)
	vertices := make([]maths.Vec, len(fitted.Vertices))
	for i, v := range fitted.Vertices {
		vertices[i] = v.Add(centre)
	}
	if original, ok := part.Shape.(*mesh.Mesh); ok {
		// Preserve the mapping from posed geometry to its skin's rest-space paint.
		var rebuilt *mesh.Mesh
		if original.Posed() {
			rest := make([]maths.Vec, len(vertices))
			for i, vertex := range vertices {
				point, found := original.NearestRestPoint(vertex)
				if !found {
					return nil, 0, fmt.Errorf("no source rest coordinate for vertex %d", i)
				}
				rest[i] = point
			}
			rebuilt, err = mesh.NewWithRestPoints(vertices, rest, fitted.Faces, fitted.Normals, true)
		} else {
			rebuilt, err = mesh.New(vertices, fitted.Faces, fitted.Normals, true)
		}
		return rebuilt, len(fitted.Faces), err
	}
	m, err := shape.NewSurfaceMesh(vertices, fitted.Faces, fitted.Normals)
	return m, len(fitted.Faces), err
}

// draw renders the requested pair of source and fitted portrait views.
func draw(call pzm.Call) error {
	a := call.Args()
	if len(a) != 7 {
		return fmt.Errorf("supply subject, mode, profile, output, width, height and renderer")
	}
	if a[1] != "stock" && a[1] != "voxel" && a[1] != "sculpt" {
		return fmt.Errorf("unknown mode %q", a[1])
	}
	w, err := strconv.Atoi(a[4])
	if err != nil {
		return err
	}
	h, err := strconv.Atoi(a[5])
	if err != nil {
		return err
	}
	if filepath.Ext(a[3]) != ".png" {
		return fmt.Errorf("output must be a PNG")
	}
	var p portrait
	var parts []thing.Thing
	if a[1] == "sculpt" {
		var camera facesculpt.Camera
		camera, parts, err = facesculpt.Sculpt(a[0], call.Out())
		p = portrait{eye: camera.Eye, aim: camera.Aim, wide: camera.Wide}
	} else {
		p, parts, err = subject(a[0], a[2])
	}
	if err != nil {
		return err
	}
	world := thing.NewWorld()
	world.Sky = sky.Gradient{
		Horizon: maths.RGB(.046, .068, .095), Zenith: maths.RGB(.10, .145, .185), Ground: maths.RGB(.046, .068, .095),
		ZenithAltitude: 22 * maths.Degree,
	}
	turn := maths.LookAt(p.eye, p.aim)
	toward := p.eye.Sub(p.aim).Unit()
	side := maths.YAxis.Cross(toward).Unit()
	// Broad emitters give eyes catchlights and show surface relief without
	// burying it under the hard shadows of point-direction lamps.
	world.Lamp(film.Sun{
		Toward:   toward.Scale(.91).Add(side.Scale(-.68)).Add(maths.YAxis.Scale(.62)).Unit(),
		Strength: maths.RGB(1.54, 1.39, 1.22), Size: 27 * maths.Degree, Disc: true,
	})
	world.Lamp(film.Sun{
		Toward:   toward.Scale(1.02).Add(side.Scale(.86)).Add(maths.YAxis.Scale(-.13)).Unit(),
		Strength: maths.RGB(.63, .74, .90), Size: 38 * maths.Degree, Disc: true,
	})
	world.Lamp(film.Sun{
		Toward:   toward.Scale(-.65).Add(side.Scale(.65)).Add(maths.YAxis.Scale(.68)).Unit(),
		Strength: maths.RGB(.65, .70, .79), Size: 25 * maths.Degree, Disc: true,
	})
	changed := 0
	for i, part := range parts {
		if a[1] == "voxel" {
			mesh, faces, err := remesh(part, p)
			if err != nil {
				return fmt.Errorf("part %d %s: %w", i, part.Material.Name, err)
			}
			if mesh != nil {
				changed++
				fmt.Fprintf(call.Out(), "fitted part %d %q: %d triangles\n", i, part.Material.Name, faces)
				part.Shape = mesh
			}
		}
		world.Add(part)
	}
	if a[1] == "voxel" && changed == 0 {
		return fmt.Errorf("the portrait has no resampled part")
	}
	pose := maths.NewSubspace(p.eye, turn, 1)
	lens, err := film.PinholeOf(p.wide * maths.Degree)
	if err != nil {
		return err
	}
	var pic *frame.Frame
	started := time.Now()
	switch a[6] {
	case "cpu":
		pic, err = trace.Sampled(world, pose, lens, 0, w, h, 2)
	case "gpu":
		var frames *gpu.Frames
		frames, err = gpu.NewFrames(gpu.NativeMeshes)
		if err != nil {
			return err
		}
		defer frames.Close()
		var stats gpu.Profile
		pic, stats, err = frames.Draw(world, 1, pose, lens, 0, w, h, 2)
		fmt.Fprintf(call.Out(), "GPU profile: %+v\n", stats)
	default:
		return fmt.Errorf("unknown renderer %q", a[6])
	}
	if err != nil {
		return err
	}
	if a[1] == "sculpt" {
		fmt.Fprintf(call.Out(), "%s sculpt: %d field meshes, render %s\n", a[0], len(parts), time.Since(started))
	} else {
		fmt.Fprintf(call.Out(), "%s %s: %d parts resampled, render %s\n", a[0], a[1], changed, time.Since(started))
	}
	out, err := os.Create(a[3])
	if err != nil {
		return err
	}
	if err := png.Encode(out, colour.Develop(pic, 1.15)); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
