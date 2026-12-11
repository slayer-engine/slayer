package set_test

import (
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/set"
)

const paintingScene = `scene:
  name: pane
  cameras: {}
  film: {width: 10, height: 10, rays: 1, filter: grid, exposure: 1, wide: 60}
  lamps:
    - name: lantern
      carries: {hand: oil, reach: bounced, stack: replace, extant: voxel}
  set:
    portals:
      - thing: pane
        front: {hand: wash, moment: -3s, cone: 0.6, soft: 0.1, screen: {view: sextants, cell: 0.05m, grain: {crystal: 1.6um, seed: 17}}}
        back: {extant: ray3d, place: {at: [2, 3, 4], rotation-degrees: [0, 90, 0]}}
`

// TestLampAccrueReadsAndDefaultsFalse reads a lamp's accrue flag from
// scenes that declare each live schema, so the schema check runs.
func TestLampAccrueReadsAndDefaultsFalse(t *testing.T) {
	scene := func(schema, carries string) string {
		return "$schema: " + schema + "\nscene:\n  name: pane\n  cameras: {}\n  film: {width: 10, height: 10, rays: 1, filter: grid, exposure: 1, wide: 60}\n  lamps:\n    - name: lantern\n      carries: {" + carries + "}\n"
	}
	schemas := []string{set.EcosystemSchema, strings.Replace(set.EcosystemSchema, "v1", "v2", 1)}
	for _, schema := range schemas {
		for carries, want := range map[string]bool{"hand: oil": false, "hand: oil, accrue: true": true, "hand: oil, accrue: false": false} {
			read, err := set.Read("pane", []byte(scene(schema, carries)))
			if err != nil {
				t.Fatal(schema, carries, err)
			}
			if got := read.PaintLamps()[0].Carries.Accrue; got != want {
				t.Fatal(schema, carries, got)
			}
		}
		for _, bad := range []string{"hand: oil, accrue: maybe", `hand: oil, accrue: "yes"`} {
			if _, err := set.Read("pane", []byte(scene(schema, bad))); err == nil {
				t.Fatal(schema, "accepted", bad)
			}
		}
	}
}

func TestPaintingDeclarationsAcrossSchemas(t *testing.T) {
	for _, schema := range []string{"", set.EcosystemSchema, strings.Replace(set.EcosystemSchema, "v1", "v2", 1)} {
		t.Run(schema, func(t *testing.T) {
			doc := paintingScene
			if schema != "" {
				doc = "$schema: " + schema + "\n" + doc
			}
			read, err := set.Read("pane", []byte(doc))
			if err != nil {
				t.Fatal(err)
			}
			if !read.HasPainting() {
				t.Fatal("missing paint")
			}
			lamp := read.PaintLamps()[0]
			c := lamp.Carries
			if lamp.Name != "lantern" || *c.Hand != "oil" || c.Stack != extant.StackReplace || c.Reach != film.ReachBounced || *c.Extant != extant.Voxel {
				t.Fatalf("lamp: %+v", lamp)
			}
			p := read.Portals()[0]
			s := p.Front.Screen
			if p.Thing != "pane" || *p.Front.Hand != "wash" || *p.Front.Moment != -3*time.Second || p.Front.Cone != 0.6 || p.Front.Soft != 0.1 || s.View != extant.Sextants || s.Cell != 0.05 || s.Grain.Seed != 17 || *p.Back.Extant != extant.Ray3D || p.Back.Place.Origin != maths.V(2, 4, -3) {
				t.Fatalf("portal: %+v", p)
			}
			*lamp.Carries.Hand = "bad"
			s.Grain.Seed = 0
			if *read.PaintLamps()[0].Carries.Hand != "oil" || read.Portals()[0].Front.Screen.Grain.Seed != 17 {
				t.Fatal("mutable set readouts")
			}
		})
	}
}

func TestInvalidPaintingDeclarations(t *testing.T) {
	for _, body := range []string{"lamps: [{name: lantern, carries: {reach: bounced}}]", "lamps: [{name: lantern, carries: {extant: voxel, stack: replace}}]", "lamps: [{name: lantern, carries: {hand: x, reach: stray}}]", "portals: [{thing: pane, front: {extant: sextants}}]", "portals: [{thing: pane, front: {hand: oil, cone: 1.5, soft: 0.1}}]", "portals: [{thing: pane, front: {screen: {view: sextants}}}]", "portals: [{thing: pane, front: {screen: {grain: {crystal: -1um}}}}]", "portals: [{thing: pane, front: {moment: -3}}]", "portals: [{thing: pane, front: {}, back: {}}]", "portals: [{thing: pane, side: {hand: oil}}]", "portals: [{thing: pane, front: {hand: a}}, {thing: pane, back: {hand: b}}]"} {
		t.Run(body, func(t *testing.T) {
			if _, err := set.Read("bad", []byte("scene:\n  "+body)); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}
