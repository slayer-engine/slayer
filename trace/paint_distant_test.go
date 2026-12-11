package trace

import (
	"image"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// cubeFaces are the twelve triangles of a cube whose eight corners
// are numbered by their bits, each turning counterclockwise seen from
// outside.
var cubeFaces = [][3]int{{0, 4, 6}, {0, 6, 2}, {1, 3, 7}, {1, 7, 5},
	{0, 1, 5}, {0, 5, 4}, {2, 6, 7}, {2, 7, 3}, {0, 2, 3}, {0, 3, 1},
	{4, 5, 7}, {4, 7, 6}}

// twoCubes is one closed mesh of two separate cubes of side one, one
// about z of minus two and one about z of minus six, so a ray down the
// z axis enters, leaves, and enters again: a solid that is not convex.
func twoCubes(t *testing.T) *mesh.Mesh {
	t.Helper()
	var corners []maths.Vec
	var faces [][3]int
	for turn, middle := range []float64{-2, -6} {
		for corner := range 8 {
			corners = append(corners, maths.V(float64(corner&1)-0.5,
				float64(corner>>1&1)-0.5, float64(corner>>2&1)-0.5+middle))
		}
		for _, face := range cubeFaces {
			faces = append(faces, [3]int{face[0] + 8*turn,
				face[1] + 8*turn, face[2] + 8*turn})
		}
	}
	made, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// oldDistantHit is the search the distant capture made before it
// followed a shape past its first hit: one ask with near of zero, and
// that hit taken or refused.
func oldDistantHit(placed placedThing, ray maths.Ray,
	start float64) (hit, bool) {
	distance, on, found := placed.reach(ray, 0, nowhere)
	if !found || distance < start {
		return hit{}, false
	}
	met := hit{thing: placed, dist: distance, on: on}
	if met.paintNormal(ray.Point(distance)).Dot(ray.Dir) > 0 {
		return hit{}, false
	}
	return met, true
}

// distantDepth captures the distant layer of a one pixel view of a
// world and gives its depth, or false if nothing was captured there.
func distantDepth(t *testing.T, world *thing.World,
	start float64) (float64, bool) {
	t.Helper()
	request := PaintRequest{World: world, Lens: film.Pinhole{},
		Size: image.Pt(1, 1), RaysPerSide: 1}
	var depth float64
	var found bool
	layer := LayerSpec{Channels: PaintOutwardNormal}
	pass := passFixture{
		spec: CaptureSpec{Size: request.Size,
			Distant: &DistantSpec{LayerSpec: layer, Start: start}},
		prepare: func(input PaintInput) PaintSampler {
			far, ok := input.Refs.Distant.At(0, 0)
			depth, found = far.Hit.Depth, ok && !math.IsInf(far.Hit.Depth, 1)
			return func(PaintQuery) PaintResult { return PaintResult{} }
		},
	}
	if _, err := RenderPaintPass(t.Context(), request, pass); err != nil {
		t.Fatal(err)
	}
	return depth, found
}

// A solid that folds back across Start is entered a second time past
// it: the ray enters the first cube at 1.5, leaves it at 2.5 and
// enters the second at 5.5, and a start of 2 takes the second entry.
func TestDistantCaptureTakesALaterEntryIntoANonConvexSolid(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: twoCubes(t)})
	depth, found := distantDepth(t, world, 2)
	if !found || depth != 5.5 {
		t.Fatalf("distant capture gave depth %v, found %v, want 5.5", depth, found)
	}
}

// A sphere that straddles Start is entered before it and left after
// it, and the exit is not a far hit.
func TestDistantCaptureRejectsTheExitOfAStraddlingSphere(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Motion: resting(maths.V(0, 0, -2))})
	if depth, found := distantDepth(t, world, 2); found {
		t.Fatalf("distant capture took the exit of a sphere, at %v", depth)
	}
}

// cubeStack is one closed mesh of count cubes of side one, the first
// about z of minus two and each next two further down, so a ray down
// the z axis crosses 2*count faces.
func cubeStack(t *testing.T, count int) *mesh.Mesh {
	t.Helper()
	var corners []maths.Vec
	var faces [][3]int
	for turn := range count {
		middle := -2 - 2*float64(turn)
		for corner := range 8 {
			corners = append(corners, maths.V(float64(corner&1)-0.5,
				float64(corner>>1&1)-0.5, float64(corner>>2&1)-0.5+middle))
		}
		for _, face := range cubeFaces {
			faces = append(faces, [3]int{face[0] + 8*turn,
				face[1] + 8*turn, face[2] + 8*turn})
		}
	}
	made, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// distantTexel captures the distant layer of a one pixel view of a
// world and gives its one texel and whether the reference holds it.
func distantTexel(t *testing.T, world *thing.World,
	start float64) (ReferenceSample, bool) {
	t.Helper()
	request := PaintRequest{World: world, Lens: film.Pinhole{},
		Size: image.Pt(1, 1), RaysPerSide: 1}
	var texel ReferenceSample
	var held bool
	layer := LayerSpec{Channels: PaintOutwardNormal}
	pass := passFixture{
		spec: CaptureSpec{Size: request.Size,
			Distant: &DistantSpec{LayerSpec: layer, Start: start}},
		prepare: func(input PaintInput) PaintSampler {
			texel, held = input.Refs.Distant.At(0, 0)
			return func(PaintQuery) PaintResult { return PaintResult{} }
		},
	}
	if _, err := RenderPaintPass(t.Context(), request, pass); err != nil {
		t.Fatal(err)
	}
	return texel, held
}

// A ray that crosses more faces than distantSteps, all before Start,
// is given up on: the texel has no data, so it is missing, region zero.
func TestDistantTexelAtTheStepBoundIsMissing(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: cubeStack(t, distantSteps)})
	texel, held := distantTexel(t, world, 1000)
	if held || texel.Hit.Kind != HitMissing || texel.Hit.Region != 0 {
		t.Fatalf("texel %v held %v, want missing with region zero", texel.Hit, held)
	}
}

// Anti-test: a ray that finds nothing and gave up nowhere sees the sky,
// which is region one and present, never missing.
func TestDistantSkyTexelIsNeverMissing(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Motion: resting(maths.V(0, 0, -2))})
	texel, held := distantTexel(t, world, 2)
	if !held || texel.Hit.Kind != HitSky || texel.Hit.Region != 1 {
		t.Fatalf("texel %v held %v, want sky with region one", texel.Hit, held)
	}
}

// Anti-test: an ordinary surface entry is present, with a region.
func TestDistantSurfaceTexelIsNeverMissing(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: twoCubes(t)})
	texel, held := distantTexel(t, world, 2)
	if !held || texel.Hit.Kind != HitSurface || texel.Hit.Region == 0 {
		t.Fatalf("texel %v held %v, want a surface with a region", texel.Hit, held)
	}
}

// Anti-test: the old single ask misses the second entry, so the test
// above can fail, while the new search finds it from the same scene.
func TestOldDistantSearchMissesALaterEntry(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: twoCubes(t)})
	scene := stage(world, 0)
	placed := scene.crowd.things[0]
	ray := maths.Ray{At: maths.V(0, 0, 0), Dir: maths.V(0, 0, -1)}
	if met, found := oldDistantHit(placed, ray, 2); found {
		t.Fatalf("the old search found %v, so the test cannot fail", met.dist)
	}
	met, found, limited := placed.distantEntry(ray, 2, nowhere)
	if !found || limited || met.dist != 5.5 {
		t.Fatalf("new search gave %v, found %v, limited %v", met.dist, found, limited)
	}
}
