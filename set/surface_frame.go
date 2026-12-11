package set

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	yaml "gopkg.in/yaml.v3"
)

// SurfaceFrame is a world-aligned tangent basis for a fixed-epoch placement.
// Its unit vectors use the set's east, north, up order on input.
type SurfaceFrame struct{ turn maths.Orientation }

// Orientation has local x east, y up, and z south.
func (frame SurfaceFrame) Orientation() maths.Orientation { return frame.turn }

// surfaceFrame reads the authored origin and basis of a local surface frame.
func (reading reader) surfaceFrame(into **SurfaceFrame) step {
	return func(_, block *yaml.Node) error {
		var upMap, northMap [3]float64
		if err := reading.keys(block, map[string]step{
			"up":    reading.three(&upMap, -1, 1),
			"north": reading.three(&northMap, -1, 1),
		}, nil); err != nil {
			return err
		}
		if err := reading.all(block, "a surface frame", "up", "north"); err != nil {
			return err
		}
		up, north := fromMap(upMap), fromMap(northMap)
		const tolerance = 1e-8
		if math.Abs(up.Len()-1) > tolerance || math.Abs(north.Len()-1) > tolerance ||
			math.Abs(up.Dot(north)) > tolerance {
			return reading.refuse(block, "surface frame requires perpendicular unit up and north vectors")
		}
		up = up.Unit()
		east := north.Cross(up).Unit()
		*into = &SurfaceFrame{turn: maths.Orientation{X: east, Y: up, Z: east.Cross(up)}}
		return nil
	}
}
