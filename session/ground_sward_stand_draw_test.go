//go:build draw

package session

import (
	"bytes"
	"os"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// swardStand is the distillery's window with a sward and nothing else on
// it, and swardStandArguments the staging's: a film as wide as the
// proof's, so the made ground is laid as finely as it drew.
var (
	swardStand          = "../testdata/sward/stand.yaml"
	swardStandArguments = []string{"-w", "540", "-h", "480", "-n", "1",
		"-at", "0"}
)

// swardStanding is what a staged world holds of a sward: the ground's
// meshes, the cover painted on them, and the blades' groups.
type swardStanding struct {
	grounds []*mesh.Mesh
	cover   texture.Cover
	groups  []*shape.MeshGroup
}

// swardStandingOf is what a staged world holds of a sward.
func swardStandingOf(world *thing.World) swardStanding {
	var made swardStanding
	for _, each := range world.Things {
		switch solid := each.Shape.(type) {
		case *shape.MeshGroup:
			made.groups = append(made.groups, solid)
		case *mesh.Mesh:
			if cover, covered := each.Material.Texture.(texture.Cover); covered {
				made.grounds = append(made.grounds, solid)
				made.cover = cover
			}
		}
	}
	return made
}

// A sward staged through the whole of staging on made ground stands:
// there are blades, every blade's foot is under the drawn ground, and the
// cover hands the grass off across the band the sward thins over.
func TestSwardStandsOnTheDrawnGround(t *testing.T) {
	if os.Getenv(shelfFolder) == "" || testing.Short() {
		t.Skip("no shelf named by SLAYER_SHELF, or short")
	}
	t.Setenv("SLAYER_CACHE", t.TempDir())
	given, err := parse(append(slices.Clone(swardStandArguments), "-set",
		swardStand), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	world, _, ready, err := staged(given)
	if ready.live != nil {
		defer ready.live.closeBeds()
	}
	if err != nil {
		t.Fatal(err)
	}
	made := swardStandingOf(world)
	if len(made.groups) == 0 || len(made.grounds) == 0 {
		t.Fatalf("%d groups of blades on %d grounds", len(made.groups),
			len(made.grounds))
	}
	feetStandUnder(t, made)
	bandIsThinnings(t, made)
}

// feetStandUnder checks every placed blade's foot is under the drawn
// ground, and says how near the surface the nearest comes.
func feetStandUnder(t *testing.T, made swardStanding) {
	t.Helper()
	under := swardGround{surfaces: made.grounds, top: 1e5}
	feet, nearest := 0, -1.0
	for _, group := range made.groups {
		for _, member := range group.Members() {
			for _, corner := range member.Mesh.(*mesh.Mesh).Points() {
				if corner.Y >= 0 {
					continue
				}
				placed := member.Space.Out(corner)
				ground, _, found := under.Under(placed.X, placed.Z)
				if !found || placed.Y > ground.Y {
					t.Fatalf("a foot at %v stands over the ground at %v, "+
						"found %v", placed, ground.Y, found)
				}
				feet, nearest = feet+1, max(nearest, placed.Y-ground.Y)
			}
		}
	}
	t.Logf("%d feet on made ground, the nearest %.4f m under it", feet,
		nearest)
}

// bandIsThinnings checks the cover's grass hands off across the band the
// set's sward thins over, about the eye the sward was laid about: the
// set's camera, which every tuft stands within the reach of.
func bandIsThinnings(t *testing.T, made swardStanding) {
	t.Helper()
	read := studySet(t, swardStand)
	ground, _ := read.Ground()
	_, layers, _ := ground.Cover()
	said, _ := layers[1].Sward()
	from, until := swardOf(said).Thinning()
	eye, handFrom, handUntil, handed := made.cover.HandOff(1)
	if !handed || handFrom != from || handUntil != until {
		t.Errorf("the cover hands off from %v to %v, said %v; the sward "+
			"thins from %v to %v", handFrom, handUntil, handed, from, until)
	}
	shot, err := read.Shot(read.Cameras()[0], func(string) (maths.Vec,
		bool) {
		return maths.Vec{}, false
	})
	if err != nil {
		t.Fatal(err)
	}
	if camera := shot.Eye().Origin; eye != camera {
		t.Errorf("the cover hands off about %v, the camera stands at %v",
			eye, camera)
	}
	for _, group := range made.groups {
		for _, member := range group.Members() {
			if far := member.Space.Origin.Sub(eye).Len(); far > until {
				t.Fatalf("a tuft stands %v m from the hand-off's eye, past "+
					"the reach %v", far, until)
			}
		}
	}
}
