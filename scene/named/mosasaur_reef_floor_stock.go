package named

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/branching"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/shape"
)

type reefTriangle = [3]maths.Vec

// reefShell makes a ribbed bivalve fragment with its rim near the floor.
// Several footprints can share the same small mesh.
func reefShell(aspect float64) (shape.Shape, error) {
	var rings [][]maths.Vec
	for row := 1; row <= 15; row++ {
		share := float64(row) / 15
		ring := make([]maths.Vec, 40)
		for index := range ring {
			angle := float64(index) * 2 * math.Pi / float64(len(ring))
			rib := .034 * math.Cos(18*angle) * share
			x := .50 * share * math.Cos(angle) * (1 + .14*math.Sin(angle))
			z := .47 * aspect * share * math.Sin(angle)
			ring[index] = maths.V(x, .018+.22*(1-share*share)+rib, z)
		}
		rings = append(rings, ring)
	}
	return geometry.FaceMesh(geometry.Loft[reefTriangle](rings), nil)
}

// reefUrchin holds the tapering spines. Place a .102 m sphere at
// (0, .083, 0) in the same stock frame for the test and its surface details.
func reefUrchin() (shape.Shape, error) {
	const count = 124
	const twist = 2.399963229728653
	var skin []reefTriangle
	centre := maths.V(0, .083, 0)
	for index := range count {
		y := 1 - 1.82*float64(index)/count
		radius := math.Sqrt(1 - y*y)
		angle := twist * float64(index)
		dir := maths.V(radius*math.Cos(angle), y, radius*math.Sin(angle))
		foot := centre.Add(dir.Scale(.091))
		reach := .14 + .068*noise.Hash(1511, int64(index))
		elbow := foot.Add(dir.Scale(reach * .58)).Add(maths.V(.004, .010, -.005))
		tip := foot.Add(dir.Scale(reach)).Add(maths.V(.011, .021, -.009))
		skin = reefTube(skin, foot, elbow, .0038, .0024)
		skin = reefTube(skin, elbow, tip, .0023, .0008)
	}
	return geometry.FaceMesh(skin, nil)
}

// reefTube appends a tapered six-sided closed tube segment from from to to.
func reefTube(skin []reefTriangle, from, to maths.Vec, foot, tip float64) []reefTriangle {
	run := to.Sub(from)
	frame, err := branching.SpaceAlong(from, run)
	if err != nil {
		return skin
	}
	const sides = 6
	length := run.Len()
	wall := geometry.TubeWall[reefTriangle](length, foot, tip, sides, false)
	pieces := append(wall, geometry.TubeCaps[reefTriangle](length, foot, tip, sides, false)...)
	for _, face := range pieces {
		skin = append(skin, reefTriangle{frame.Out(face[0]), frame.Out(face[1]), frame.Out(face[2])})
	}
	return skin
}
