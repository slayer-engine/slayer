//go:build draw

package session

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// the field study's staging
var (
	// fieldStudy is the distillery's window with a field of maize on its
	// made ground and nothing else but two people.
	fieldStudy = "../testdata/maize/study.yaml"
	// fieldStudyArguments is the staging's: a film as wide as the
	// proof's, so the made ground is laid as finely as it drew.
	fieldStudyArguments = []string{"-w", "540", "-h", "480", "-n", "1",
		"-at", "0"}
)

// footDepth is how far under a plant's root, metres, a point of a mesh
// must be to be its stalk's foot: below any leaf, above the foot's 5 cm;
// and fieldStudyName is the study's field's name, which its plants'
// materials are named by.
const (
	footDepth      = 0.04
	fieldStudyName = "the study, "
)

// A field staged through the whole of staging on made ground stands:
// there are plants, and every point of every stalk's foot is under the
// drawn ground.
func TestAFieldStandsOnTheMadeGround(t *testing.T) {
	if os.Getenv(shelfFolder) == "" || testing.Short() {
		t.Skip("no shelf named by SLAYER_SHELF, or short")
	}
	t.Setenv("SLAYER_CACHE", t.TempDir())
	given, err := parse(append(slices.Clone(fieldStudyArguments), "-set",
		fieldStudy), &bytes.Buffer{})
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
	var plants []*shape.MeshGroup
	for _, each := range world.Things {
		if group, grouped := each.Shape.(*shape.MeshGroup); grouped &&
			strings.HasPrefix(each.Material.Name, fieldStudyName) {
			plants = append(plants, group)
		}
	}
	if len(plants) == 0 || len(made.grounds) == 0 {
		t.Fatalf("%d groups of plants on %d grounds", len(plants),
			len(made.grounds))
	}
	under := swardGround{surfaces: made.grounds, top: 1e5}
	feet := 0
	for _, group := range plants {
		for _, member := range group.Members() {
			for _, corner := range member.Mesh.(*mesh.Mesh).Points() {
				if corner.Y > -footDepth {
					continue
				}
				placed := member.Space.Out(corner)
				ground, _, found := under.Under(placed.X, placed.Z)
				if !found || placed.Y >= ground.Y {
					t.Fatalf("a foot at %v stands over the ground at %v, "+
						"found %v", placed, ground.Y, found)
				}
				feet++
			}
		}
	}
	if feet == 0 {
		t.Fatal("no feet")
	}
	t.Logf("%d points of feet under the made ground", feet)
}
