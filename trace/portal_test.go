package trace

import (
	"context"
	"image"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

func portalPane() *thing.Thing {
	return &thing.Thing{Shape: shape.Plane{}, Material: &thing.Material{Through: 1, Index: 1}, Motion: thing.Still(maths.Subspace{Origin: maths.V(0, 0, -1), Orientation: maths.Rotation(maths.XAxis, math.Pi/2)})}
}
func portalBall(at maths.Vec, l maths.Light) *thing.Thing {
	return &thing.Thing{Shape: shape.Sphere{Radius: .5}, Material: &thing.Material{Glow: l}, Motion: thing.Still(maths.Subspace{Origin: at})}
}
func TestPortalMomentAndPlaceInTransmittedRay(t *testing.T) {
	red, blue := maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	pane := portalPane()
	source := &thing.World{Things: []*thing.Thing{pane, portalBall(maths.V(0, 0, -3), red)}}
	at := 3 * time.Second
	offset := -time.Second
	place := maths.Subspace{Origin: maths.V(2, 0, 0)}
	calls := 0
	crossing := Crossing{Moment: &offset, Place: &place}
	config := Paint{Portals: []Portal{{1, crossing, Crossing{Moment: &offset}}}, MomentWorld: func(ctx context.Context, instant time.Duration) (*thing.World, error) {
		calls++
		if instant != at+offset {
			t.Fatalf("staged %s", instant)
		}
		return &thing.World{Things: []*thing.Thing{pane, portalBall(maths.V(2, 0, -3), blue)}}, nil
	}}
	req := PaintRequest{World: source, At: at, Size: image.Pt(1, 1), RaysPerSide: 1}
	f, err := RenderPaint(context.Background(), req, config)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.At(0, 0).Light(); got != blue || calls != 1 {
		t.Fatalf("portal pixel %v, stages %d", got, calls)
	}
	config.Portals[0].Front = Crossing{}
	f, err = RenderPaint(context.Background(), req, config)
	if err != nil || f.At(0, 0).Light() != red {
		t.Fatalf("back leaked onto front: pixel %v error %v", f, err)
	}
}
func TestPortalNestingRestoresExactParent(t *testing.T) {
	world := &thing.World{Things: []*thing.Thing{portalPane(), portalPane()}}
	a, b := HandID(2), HandID(3)
	delta := maths.Subspace{Origin: maths.V(7, 0, 0), Orientation: maths.Rotation(maths.YAxis, math.Pi/2)}
	scene := stage(world, 0)
	config := Paint{Hands: make([]HandSpec, 3), Portals: []Portal{{1, Crossing{Hand: &a, Place: &delta}, Crossing{}}, {2, Crossing{Hand: &b, Stack: StackReplace}, Crossing{}}}}
	if err := preparePortalWorlds(context.Background(), view{world: world}, scene, config, false); err != nil {
		t.Fatal(err)
	}
	initial := look{state: &rayState{hands: [maxHands]HandID{1}, stacked: 1}}
	leg := func(in look, index int, front bool) look {
		z := maths.ZAxis
		if front {
			z = z.Neg()
		}
		in.ray = maths.Ray{At: maths.V(0, 0, -1), Dir: z}
		return scene.crossPortal(in, hit{thing: scene.crowd.things[index]}, in)
	}
	outer := leg(initial, 0, true)
	inner := leg(outer, 1, true)
	if outer.state.stacked != 2 || outer.state.depth != 1 || outer.ray.Dir.Sub(delta.Orientation.Out(maths.ZAxis.Neg())).Len() > 1e-10 || outer.ray.At != delta.Out(maths.V(0, 0, -1)) || inner.state.hands[0] != b || inner.state.stacked != 1 || inner.state.depth != 2 {
		t.Fatalf("outer %+v inner %+v", outer.state, inner.state)
	}
	restored := leg(inner, 1, false)
	if restored.state != outer.state || leg(restored, 0, false).state != initial.state {
		t.Fatal("matching exit did not restore the parent")
	}
	if leg(initial, 0, false).state != initial.state {
		t.Fatal("wrong side selected")
	}
	leg(inner, 0, false)
	if err := scene.refusal(); err == nil {
		t.Fatal("non-nested exit accepted")
	}
}
func TestPortalSoftEdgeIsStratifiedAtEachDepth(t *testing.T) {
	c := Crossing{Cone: .25, Soft: .5}
	if c.weight(1) != 1 || c.weight(math.Cos(.8)) != 0 || math.Abs(c.weight(math.Cos(.5))-.5) > 1e-12 {
		t.Fatal("wrong cone profile")
	}
	for _, d := range []uint8{0, 3} {
		count := 0
		for i := range 32 {
			r := look{state: &rayState{depth: d}, paint: paintSelection{seed: 19, parts: 32, part: i, made: true}}
			if portalSelected(r, 7, .5) {
				count++
			}
		}
		if count != 16 {
			t.Fatalf("depth %d selected %d", d, count)
		}
	}
}
func TestPortalWorldRefusalsBeforeUse(t *testing.T) {
	s := extant.Sextants
	bad := maths.Subspace{Scale: 2}
	for _, c := range []Crossing{{Extant: &s}, {Soft: 1}, {Cone: math.NaN()}, {Place: &bad}, {Stack: StackReplace}} {
		if err := c.validatePortal(0); err == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
	world := &thing.World{Things: []*thing.Thing{portalPane()}}
	for _, portals := range [][]Portal{{{Surface: 2}}, {{Surface: 1}, {Surface: 1}}} {
		scene := stage(world, 0)
		if err := preparePortalWorlds(context.Background(), view{world: world}, scene, Paint{Portals: portals}, false); err == nil || scene.portalWorlds != nil {
			t.Fatalf("accepted %+v", portals)
		}
	}
}
