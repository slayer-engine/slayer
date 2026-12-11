package trace

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The sizes the moment memory benchmark makes its scene with.
const (
	// momentStaticThings stands in for a stand of trees.
	momentStaticThings = 200
	// momentSphereSplits is how many times an icosahedron's faces are
	// split in four: 20 faces, then 80, then 320.
	momentSphereSplits = 2
	// momentGridWidth is how many things lie along one side of the grid.
	momentGridWidth = 15
	// momentGridSpacing is the distance between neighbouring things.
	momentGridSpacing = 3.0
	// momentStep is the offset between neighbouring moments.
	momentStep = time.Second
	// momentPortalCrossings is how many offsets one portal can carry.
	momentPortalCrossings = 2
)

// momentOffsets is how many moment offsets each benchmark case stages.
var momentOffsets = []int{0, 1, 2, 4}

// icosahedronCorners are the twelve corners of an icosahedron, before they
// are pushed out to the unit sphere.
func icosahedronCorners() []maths.Vec {
	golden := (1 + math.Sqrt(5)) / 2 // defined: the golden ratio
	return []maths.Vec{
		maths.V(-1, golden, 0), maths.V(1, golden, 0),
		maths.V(-1, -golden, 0), maths.V(1, -golden, 0),
		maths.V(0, -1, golden), maths.V(0, 1, golden),
		maths.V(0, -1, -golden), maths.V(0, 1, -golden),
		maths.V(golden, 0, -1), maths.V(golden, 0, 1),
		maths.V(-golden, 0, -1), maths.V(-golden, 0, 1),
	}
}

// icosahedronFaces are the twenty faces of an icosahedron, each turning
// counterclockwise seen from outside.
var icosahedronFaces = [][3]int{
	{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11},
	{1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8},
	{3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9},
	{4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1},
}

// momentSphere is a closed mesh of a unit sphere, split the given number
// of times from an icosahedron.
func momentSphere(tb testing.TB, splits int) *shape.Mesh {
	tb.Helper()
	vertices := icosahedronCorners()
	faces := icosahedronFaces
	for range splits {
		vertices, faces = splitFaces(vertices, faces)
	}
	for index, corner := range vertices {
		vertices[index] = corner.Scale(1 / corner.Len())
	}
	mesh, err := shape.NewMesh(vertices, faces, nil, false)
	if err != nil {
		tb.Fatal(err)
	}
	return mesh
}

// splitFaces cuts every face in four at the middles of its edges.
func splitFaces(vertices []maths.Vec, faces [][3]int) ([]maths.Vec, [][3]int) {
	middles := map[[2]int]int{}
	middle := func(one, other int) int {
		key := [2]int{min(one, other), max(one, other)}
		if at, ok := middles[key]; ok {
			return at
		}
		half := vertices[one].Add(vertices[other]).Scale(.5)
		vertices = append(vertices, half.Scale(1/half.Len()))
		middles[key] = len(vertices) - 1
		return middles[key]
	}
	var made [][3]int
	for _, face := range faces {
		a, b, c := middle(face[0], face[1]), middle(face[1], face[2]), middle(face[2], face[0])
		made = append(made, [3]int{face[0], a, c}, [3]int{face[1], b, a},
			[3]int{face[2], c, b}, [3]int{a, b, c})
	}
	return vertices, made
}

// drift is a motion that moves along x one unit each second.
type drift struct{}

// At is the place along x the thing has reached.
func (drift) At(elapsed time.Duration) maths.Subspace {
	return maths.Subspace{Origin: maths.V(elapsed.Seconds(), 0, -momentGridSpacing)}
}

// momentWorld is a pane to be the portal, a drifting ball, and the static
// meshes laid out on a grid.
func momentWorld(tb testing.TB) *thing.World {
	tb.Helper()
	world := &thing.World{Things: []*thing.Thing{portalPane(),
		{Shape: shape.Sphere{Radius: .5}, Material: &thing.Material{}, Motion: drift{}}}}
	trunk := &thing.Material{Glow: maths.RGB(.2, .3, .1)}
	for index := range momentStaticThings {
		at := maths.V(float64(index%momentGridWidth)*momentGridSpacing,
			float64(index/momentGridWidth)*momentGridSpacing, 1)
		world.Things = append(world.Things, &thing.Thing{
			Shape: momentSphere(tb, momentSphereSplits), Material: trunk,
			Motion: thing.Still(maths.Subspace{Origin: at})})
	}
	return world
}

// momentConfig is a paint whose portal and regions ask for the given number
// of moment offsets, and whose moment worlds are the one world, so every
// static thing is the same pointer in every moment.
func momentConfig(world *thing.World, offsets int) Paint {
	moment := func(index int) Crossing {
		later := time.Duration(index+1) * momentStep
		return Crossing{Moment: &later}
	}
	conf := Paint{MomentWorld: func(context.Context, time.Duration) (*thing.World, error) {
		return world, nil
	}}
	var portal Portal
	portal.Surface = 1
	for index := range offsets {
		switch {
		case index == 0:
			portal.Front = moment(index)
		case index < momentPortalCrossings:
			portal.Back = moment(index)
		default:
			conf.Regions = append(conf.Regions, LensRegion{Start: moment(index)})
		}
	}
	conf.Portals = []Portal{portal}
	return conf
}

// BenchmarkMomentWorlds reports what staging the portal worlds costs for
// a crowd of static meshes and one moving thing, with no moment offsets and
// with one, two and four.
func BenchmarkMomentWorlds(b *testing.B) {
	world := momentWorld(b)
	for _, offsets := range momentOffsets {
		b.Run(fmt.Sprintf("K=%d", offsets), func(b *testing.B) {
			conf := momentConfig(world, offsets)
			seen := view{world: world, width: 1, height: 1, rays: 1}
			b.ReportAllocs()
			for range b.N {
				scene, err := stagePortalScene(b.Context(), seen, conf)
				if err != nil {
					b.Fatal(err)
				}
				if got := len(scene.portalWorlds.source); got != offsets+1 {
					b.Fatalf("%d worlds staged, want %d", got, offsets+1)
				}
			}
		})
	}
}
