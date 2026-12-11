package session

import (
	"reflect"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/plants/grasses"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/slayer/set"
)

// the numbers the sward ground tests are drawn with
const (
	// swardTestRise is how far the test's ground rises a metre east, and
	// swardTestSide how wide its square is, metres. Picked.
	swardTestRise = 0.5
	swardTestSide = 10
	// swardTestTolerance is how near two points must be to be one.
	swardTestTolerance = 1e-9 // picked: a rounding
)

// swardTestGround is a square of ground rising east, as drawn meshes.
func swardTestGround(t *testing.T) swardGround {
	t.Helper()
	high := swardTestRise * swardTestSide
	corners := []maths.Vec{maths.V(0, 0, 0), maths.V(0, 0, swardTestSide),
		maths.V(swardTestSide, high, swardTestSide),
		maths.V(swardTestSide, high, 0)}
	made, err := mesh.New(corners, [][3]int{{0, 1, 2}, {0, 2, 3}}, nil,
		false)
	if err != nil {
		t.Fatal(err)
	}
	return swardGround{surfaces: []*mesh.Mesh{made}, top: high + swardAbove}
}

// The ground under a place is where a ray dropped there meets the drawn
// mesh, and the mesh's normal there, turned up.
func TestSwardGroundIsTheMeshUnderAPlace(t *testing.T) {
	point, normal, found := swardTestGround(t).Under(4, 3)
	want := maths.V(4, swardTestRise*4, 3)
	way := maths.V(-swardTestRise, 1, 0).Unit()
	if !found || point.Sub(want).Len() > swardTestTolerance ||
		normal.Sub(way).Len() > swardTestTolerance {
		t.Errorf("under (4, 3): %v facing %v, found %v; want %v facing %v",
			point, normal, found, want, way)
	}
}

// Anti: past the drawn ground there is no ground under a place.
func TestSwardGroundHasNoneOffTheMesh(t *testing.T) {
	if _, _, found := swardTestGround(t).Under(swardTestSide*2,
		3); found {
		t.Error("ground found off the mesh")
	}
}

// The distillery's copies the sward was drawn from, before and after.
const (
	swardBefore = "../testdata/sward/before.yaml"
	swardAfter  = "../testdata/sward/after.yaml"
	// swardGrass is the number of the grass among the copies' surfaces.
	swardGrass = 2
)

// The distillery's copy after the sward reads, with its schema, and its
// grass grows the sward; the copy before grows none.
func TestTheDistillerysCopiesSayTheirSward(t *testing.T) {
	for path, wanted := range map[string]bool{swardBefore: false,
		swardAfter: true} {
		ground, _ := studySet(t, path).Ground()
		_, layers, _ := ground.Cover()
		if _, said := layers[swardGrass].Sward(); said != wanted {
			t.Errorf("%s: the grass's sward said %v, want %v", path, said,
				wanted)
		}
	}
}

// A set's sward reaches the grasses key for key.
func TestSwardOfCarriesEveryKey(t *testing.T) {
	said := set.CoverSward{Height: 0.08, Spread: 0.4, Width: 0.003,
		Density: 6000, Bend: 0.5, Dry: 0.1, Straw: [3]float64{0.3, 0.27,
			0.15}, Tussocks: 0.02, TussockHeight: 0.25, Near: 20, Seed: 9,
		Colours: [][3]float64{{0.1, 0.18, 0.04}, {0.13, 0.21, 0.06}}}
	want := grasses.Sward{Height: 0.08, Spread: 0.4, Width: 0.003,
		Density: 6000, Bend: 0.5, Dry: 0.1,
		Straw:    maths.RGB(0.3, 0.27, 0.15),
		Tussocks: 0.02, TussockHeight: 0.25, Near: 20, Seed: 9,
		Colours: []maths.Light{maths.RGB(0.1, 0.18, 0.04),
			maths.RGB(0.13, 0.21, 0.06)}}
	if got := swardOf(said); !reflect.DeepEqual(got, want) {
		t.Errorf("sward %+v, want %+v", got, want)
	}
}
