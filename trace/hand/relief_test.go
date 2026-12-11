package hand

import (
	"context"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

const (
	// reliefRadius is the radius of the strokes the relief tests lay.
	reliefRadius = 0.5
	// reliefTurn is how far the turned hits of the relief tests are turned
	// about the vertical, in radians.
	reliefTurn = 1.0
	// raisedBy is the height, in radii, of the ridge brushes.
	raisedBy = 2.0
	// manyScale is a scale that is not one.
	manyScale = 3.0
	// pileScale is the second pile stroke's scale.
	pileScale = 2.0
	// pileCover is the cover of each of the two strokes of the pile.
	pileCover = 0.5
	// pileJoined is the cover two strokes of pileCover join to.
	pileJoined = 1 - (1-pileCover)*(1-pileCover)
	// rakingStrength is the strength of the lamp of the render test.
	rakingStrength = 3.0
	// rakingElevation is how high above the floor the raking lamp stands, as
	// a share of its horizontal distance.
	rakingElevation = 0.3
	// paintGrey is the reflectance of the paint of the render test.
	paintGrey = 0.6
)

// altered plants a wrong builder: the real index, asked a changed query and
// answering a changed deposit. A nil change leaves things as they are.
func altered(name string, before func(trace.HandQuery) trace.HandQuery,
	after func([]stroke, trace.HandQuery, trace.Deposit) trace.Deposit) namedBuilder {
	return namedBuilder{name, func(t testing.TB, strokes []stroke, b brush,
		c composer, facing float64) rig {
		inner := trueIndex(t, strokes, b, c, facing)
		return rig{func(query trace.HandQuery) trace.Deposit {
			asked := query
			if before != nil {
				asked = before(query)
			}
			given := inner.deposit(asked)
			if after != nil {
				given = after(strokes, query, given)
			}
			return given
		}, inner.overflow}
	}}
}

// turnedAbout is a hit of the plane at a point, in a surface space turned
// about the vertical by an angle. The point and the normal are in the
// surface's space, and the outward normal is the normal turned out of it.
func turnedAbout(point maths.Vec, angle float64) trace.HandQuery {
	space := maths.Subspace{Orientation: maths.Rotation(maths.YAxis, angle)}
	query := hitAt(point, upward)
	query.Hit.Space = space
	query.Hit.OutwardNormal = space.Orientation.Out(upward)
	return query
}

// ridge is a brush of full cover and a thickness of one, with the same
// height and slope everywhere.
func ridge(height, slope float64) brush {
	return func(footprint) mark {
		return mark{cover: 1, thickness: 1, height: height, slope: slope}
	}
}

// along is a stroke along the x axis, from end to end, of the radius.
func along(radius float64) stroke {
	return lane(radius, maths.V(-2, 0, 0), maths.V(4, 0, 0))
}

// TestAFlatMarkLeavesHeightZeroAndTheNormalUnchanged proves a mark of no
// height and no slope gives no height and no normal, which the stack reads
// as unchanged, and that a mark of height and no slope raises the paint
// without tilting it.
func TestAFlatMarkLeavesHeightZeroAndTheNormalUnchanged(t *testing.T) {
	rule := func(t testing.TB, build builder) error {
		query := turnedAbout(maths.V(1, 0, 0.1), reliefTurn)
		flat := build(t, []stroke{along(1)}, ridge(0, 0), echo, 0).deposit(query)
		level := build(t, []stroke{along(1)}, ridge(raisedBy, 0), echo, 0).
			deposit(query)
		switch {
		case flat.Cover != 1:
			return fmt.Errorf("the flat mark did not cover: %+v", flat)
		case flat.Height != 0 || flat.Normal != (maths.Vec{}):
			return fmt.Errorf("a flat mark gave height %v, normal %v",
				flat.Height, flat.Normal)
		case level.Height != raisedBy || level.Normal != (maths.Vec{}):
			return fmt.Errorf("a level mark gave height %v, normal %v",
				level.Height, level.Normal)
		}
		return nil
	}
	proves(t, rule,
		altered("a normal always given", nil, func(_ []stroke,
			query trace.HandQuery, d trace.Deposit) trace.Deposit {
			d.Normal = query.Hit.OutwardNormal
			return d
		}),
		altered("a base height", nil, func(_ []stroke, _ trace.HandQuery,
			d trace.Deposit) trace.Deposit {
			d.Height += 0.1
			return d
		}))
}

// TestHeightIsInSceneUnitsAndThicknessIsNot proves the height is the mark's
// height times the stroke's radius times its scale, a zero scale being one,
// and that the thickness is the mark's own at every scale.
func TestHeightIsInSceneUnitsAndThicknessIsNot(t *testing.T) {
	rule := func(t testing.TB, build builder) error {
		for _, scale := range []float64{0, 1, manyScale} {
			held := along(reliefRadius)
			held.scale = scale
			got := build(t, []stroke{held}, ridge(raisedBy, 0), echo, 0).
				deposit(turnedAbout(maths.V(1, 0, 0.1), 0))
			want := raisedBy * reliefRadius
			if scale != 0 {
				want *= scale
			}
			if math.Abs(got.Height-want) > tolerance || got.Thickness != 1 {
				return fmt.Errorf("at scale %v height %v thickness %v, want %v and 1",
					scale, got.Height, got.Thickness, want)
			}
		}
		return nil
	}
	proves(t, rule,
		reshaped("the scale ignored", func(strokes []stroke) []stroke {
			for i := range strokes {
				strokes[i].scale = 1
			}
			return strokes
		}),
		altered("the radius left out", nil, func(strokes []stroke,
			_ trace.HandQuery, d trace.Deposit) trace.Deposit {
			d.Height /= strokes[0].radius
			return d
		}),
		altered("the thickness scaled", nil, func(strokes []stroke,
			_ trace.HandQuery, d trace.Deposit) trace.Deposit {
			d.Thickness *= max(strokes[0].scale, 1)
			return d
		}))
}

// TestTheNormalTiltsTowardTheLowerSide proves the normal leans away from
// the side the paint rises toward, in world space through the hit's own
// space. With the path along x and the stroke facing up, the stroke's left
// is minus z, so a positive slope rises toward minus z and the normal
// leans to plus z, and a negative slope the other way.
func TestTheNormalTiltsTowardTheLowerSide(t *testing.T) {
	rule := func(t testing.TB, build builder) error {
		for _, angle := range []float64{0, reliefTurn} {
			turn := maths.Rotation(maths.YAxis, angle)
			for _, slope := range []float64{1, -1} {
				got := build(t, []stroke{along(1)}, ridge(raisedBy, slope), echo, 0).
					deposit(turnedAbout(maths.V(1, 0, 0.1), angle))
				want := turn.Out(maths.V(0, 1, slope)).Unit()
				lower := turn.Out(maths.V(0, 0, slope))
				if !got.Normal.Near(want, tolerance) ||
					math.Abs(got.Normal.Len()-1) > tolerance ||
					got.Normal.Dot(lower) <= 0 {
					return fmt.Errorf("turn %v slope %v gave normal %v, want %v",
						angle, slope, got.Normal, want)
				}
			}
		}
		return nil
	}
	proves(t, rule,
		altered("tilted toward the higher side", nil, func(_ []stroke,
			query trace.HandQuery, d trace.Deposit) trace.Deposit {
			d.Normal = query.Hit.OutwardNormal.Scale(2).Sub(d.Normal).Unit()
			return d
		}),
		altered("the hit's space left out", func(query trace.HandQuery) trace.HandQuery {
			query.Hit.Space = maths.Subspace{}
			return query
		}, nil),
		altered("a normal that is not unit", nil, func(_ []stroke,
			_ trace.HandQuery, d trace.Deposit) trace.Deposit {
			d.Normal = d.Normal.Scale(2)
			return d
		}))
}

// pileUp is two strokes that cross, with a brush that gives each its own
// cover, height and slope by its seed. The first runs along x, radius one,
// the second along z, radius two and scale two.
func pileUp() ([]stroke, brush) {
	first := lane(1, maths.V(-2, 0, 0), maths.V(2, 0, 0))
	first.seed = 1
	second := lane(2, maths.V(0, 0, -3), maths.V(0, 0, 3))
	second.seed, second.scale = 2, pileScale
	brushed := func(f footprint) mark {
		if f.seed == 1 {
			return mark{cover: pileCover, thickness: 1, height: 1, slope: 0.5}
		}
		return mark{cover: pileCover, thickness: 1, height: 3, slope: -1}
	}
	return []stroke{first, second}, brushed
}

// TestStrokesPileTheirReliefByCover proves what a hand with two strokes
// over a hit gives: the cover-weighted sum of their heights in scene units,
// shared over the joined cover, and the normal tilted by the cover-weighted
// sum of their slopes along their own across directions, whichever order
// they are drawn in.
func TestStrokesPileTheirReliefByCover(t *testing.T) {
	// The first stroke is raised 1*1*1, and its slope of one half is along
	// (0, 0, -1); the second is raised 3*2*2, with a slope of minus one
	// along (1, 0, 0). Each is weighted by its cover, and the sum shared
	// over the joined cover.
	const weighted = pileCover*1 + pileCover*3*2*pileScale
	tilt := maths.V(-pileCover, 0, -pileCover*0.5).Scale(1 / pileJoined)
	want := maths.V(0, 1, 0).Sub(tilt).Unit()
	rule := func(t testing.TB, build builder) error {
		strokes, brushed := pileUp()
		query := turnedAbout(maths.V(0.3, 0, 0.2), 0)
		for _, order := range [][]stroke{strokes, {strokes[1], strokes[0]}} {
			got := build(t, cloned(order), brushed, glaze, 0).deposit(query)
			if math.Abs(got.Cover-pileJoined) > tolerance ||
				math.Abs(got.Height*got.Cover-weighted) > tolerance ||
				!got.Normal.Near(want, tolerance) {
				return fmt.Errorf("got height %v cover %v normal %v, want %v "+
					"weighted over %v and normal %v", got.Height, got.Cover,
					got.Normal, weighted, pileJoined, want)
			}
		}
		return nil
	}
	proves(t, rule,
		reshaped("the top stroke only", func(strokes []stroke) []stroke {
			return strokes[1:]
		}),
		reshaped("the bottom stroke only", func(strokes []stroke) []stroke {
			return strokes[:1]
		}),
		altered("a mean, not a sum", nil, func(_ []stroke, _ trace.HandQuery,
			d trace.Deposit) trace.Deposit {
			d.Height /= 2
			return d
		}),
		altered("not shared over the cover", nil, func(_ []stroke,
			_ trace.HandQuery, d trace.Deposit) trace.Deposit {
			d.Height *= d.Cover
			return d
		}))
}

// parabola is a brush that rises to a crest down the stroke's middle: a
// height of one less the square of the distance across, whose slope across
// is minus twice that distance. With none, it is the same stroke, flat.
func parabola(none bool) brush {
	return func(f footprint) mark {
		if none {
			return mark{cover: 1}
		}
		return mark{cover: 1, height: 1 - f.across*f.across,
			slope: -2 * f.across}
	}
}

// sampling is a hand that gives the sampler it is given.
type sampling struct{ sampler trace.HandSampler }

// Capture asks for nothing.
func (s sampling) Capture(trace.PaintView) (trace.CaptureSpec, error) {
	return trace.CaptureSpec{}, nil
}

// PrepareHand gives the sampler.
func (s sampling) PrepareHand(context.Context, trace.PaintInput) (
	trace.HandSampler, error) {
	return s.sampler, nil
}

// brightness is how bright a light is, summed over its channels.
func brightness(light maths.Light) float64 { return light.R + light.G + light.B }

// raked is the brightness of the one pixel of a view of a floor, with a
// stroke along x painted over it by an index of the builder with a brush,
// under a low sun toward a direction. The pixel looks at the stroke's
// minus z flank, where across is positive.
func raked(t testing.TB, build builder, brushed brush, toward maths.Vec) float64 {
	t.Helper()
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Plane{},
		Material: &thing.Material{Name: "floor", Colour: maths.Grey(paintGrey)}})
	world.Lamp(thing.Sun(toward, maths.Grey(rakingStrength)))
	from, aim := maths.V(0, 3, 1.2), maths.V(0, 0, -reliefRadius/2)
	request := trace.PaintRequest{World: world, Eye: maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, aim)}, Size: image.Pt(1, 1),
		RaysPerSide: 1}
	held := along(reliefRadius)
	held.surface = 1
	held.paint.reflectance = maths.Grey(paintGrey)
	sampler := build(t, []stroke{held}, brushed, topmost, 0).deposit
	conf := trace.Paint{Hands: []trace.HandSpec{{Name: "relief",
		Hand: sampling{sampler}}}, Stack: []trace.HandID{1}}
	got, err := trace.RenderPaint(t.Context(), request, conf)
	if err != nil {
		t.Fatal(err)
	}
	return brightness(got.Pix[0].Light())
}

// TestRakingLightShadesAStrokeWithReliefDifferently proves, through a real
// render, that a stroke with relief is not shaded as the same stroke flat:
// lit from the side its normal leans to, it is brighter, and from the other
// side, darker.
func TestRakingLightShadesAStrokeWithReliefDifferently(t *testing.T) {
	// On the stroke's minus z flank the paint rises toward the crest, which
	// is toward plus z, so the normal leans to minus z.
	leaning := maths.V(0, rakingElevation, -1)
	away := maths.V(0, rakingElevation, 1)
	rule := func(t testing.TB, build builder) error {
		flatNear := raked(t, build, parabola(true), leaning)
		flatAway := raked(t, build, parabola(true), away)
		nearer := raked(t, build, parabola(false), leaning)
		farther := raked(t, build, parabola(false), away)
		if !(nearer > flatNear) || !(farther < flatAway) {
			return fmt.Errorf("with relief %v and %v, flat %v and %v: want "+
				"brighter lit from the lean and darker from the other side",
				nearer, farther, flatNear, flatAway)
		}
		return nil
	}
	proves(t, rule,
		altered("relief dropped", nil, func(_ []stroke, _ trace.HandQuery,
			d trace.Deposit) trace.Deposit {
			d.Height, d.Normal = 0, maths.Vec{}
			return d
		}),
		altered("tilted the wrong way", nil, func(_ []stroke,
			query trace.HandQuery, d trace.Deposit) trace.Deposit {
			if d.Normal != (maths.Vec{}) {
				d.Normal = query.Hit.OutwardNormal.Scale(2).Sub(d.Normal).Unit()
			}
			return d
		}))
}
