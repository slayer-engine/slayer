package hand

import (
	"fmt"
	"math"
	"math/rand/v2"
	"net/http/httptest"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

const (
	// paintedSurface and otherSurface are the surfaces the index tests paint.
	paintedSurface trace.SurfaceID = 7
	otherSurface   trace.SurfaceID = 8
	// probeStep and probeSkew lay a grid of probes that keeps off the
	// capsule's exact edge.
	probeStep = 0.25
	probeSkew = 0.0137
	// tolerance is how close two footprints' numbers must be.
	tolerance = 1e-9
	// pileSize is more strokes than one point is composed from.
	pileSize = maxOverlap + 6
	// hitsPerWorker and workers are the load of the shared-index test.
	hitsPerWorker = 500
	workers       = 8
	// angleDegrees converts a facing test's angles.
	angleDegrees = math.Pi / 180
)

var (
	// upward is the outward normal of the plane the tests lay strokes on,
	// the plane of x and z.
	upward = maths.V(0, 1, 0)
	// frontward is the normal of a trunk's front face.
	frontward = maths.V(0, 0, 1)
)

// lane is a stroke of the painted surface along points, facing upward.
func lane(radius float64, points ...maths.Vec) stroke {
	return stroke{surface: paintedSurface, path: points, facing: upward,
		radius: radius, opacity: 1, mix: pigment.Mix{Palette: chartName}}
}

// hitAt is a hit of the painted surface at a point with a normal, both in
// the surface's own space.
func hitAt(point, normal maths.Vec) trace.HandQuery {
	return trace.HandQuery{Hit: trace.SurfaceSample{Kind: trace.HitSurface,
		LocalNormal: normal, OutwardNormal: normal, Anchor: trace.Anchor{Kind: trace.AnchorObjectPoint,
			SurfaceID: paintedSurface, Local: point}}}
}

// onFloor is a hit of the plane at x and z.
func onFloor(x, z float64) trace.HandQuery {
	return hitAt(maths.V(x, 0, z), upward)
}

// solid is a brush that covers fully with a thickness of one everywhere.
func solid(footprint) mark { return mark{cover: 1, thickness: 1} }

// ruler is a brush that writes its footprint into its mark, so that a test
// can read where the index put a point.
func ruler(f footprint) mark {
	return mark{cover: 1, thickness: f.length, height: f.along, slope: f.across}
}

// echo is a composer that keeps only the last mark, with its numbers.
func echo(_ trace.Deposit, _ layer, m mark) trace.Deposit {
	return trace.Deposit{Cover: m.cover, Thickness: m.thickness,
		Height: m.height, Scatter: maths.RGB(m.slope, 0, 0)}
}

// topmost is a composer of opaque paint: the last stroke's colour shows.
func topmost(_ trace.Deposit, paint layer, _ mark) trace.Deposit {
	return trace.Deposit{Reflectance: paint.reflectance, Cover: 1}
}

// firstWins is a wrong composer: what is beneath stays.
func firstWins(inner composer) composer {
	return func(beneath trace.Deposit, paint layer, m mark) trace.Deposit {
		if beneath.Cover > 0 {
			return beneath
		}
		return inner(beneath, paint, m)
	}
}

// tally is a composer that records which strokes it saw, by their number,
// which is the first channel of the layer's absorption: how many, their sum
// and sum of squares, how many came out of draw order, and the last.
func tally(beneath trace.Deposit, paint layer, _ mark) trace.Deposit {
	number := paint.absorption.R
	out := beneath
	out.Cover = 1
	out.Thickness += number
	out.Absorption.G += number * number
	out.Scatter.R++
	if number < beneath.Reflectance.R {
		out.Scatter.G++
	}
	out.Reflectance.R = number
	return out
}

// rig is an index as a test sees it: what answers a hit, and its overflow.
type rig struct {
	deposit  func(trace.HandQuery) trace.Deposit
	overflow func() uint64
}

// builder makes a rig over strokes, with a brush, a composer and a facing
// limit, and a cover of one.
type builder func(t testing.TB, strokes []stroke, b brush, c composer,
	facing float64) rig

// trueIndex is the real index.
func trueIndex(t testing.TB, strokes []stroke, b brush, c composer,
	facing float64) rig {
	t.Helper()
	index, err := newStrokeIndex(strokes, b, c, facing, 1)
	if err != nil {
		t.Fatal(err)
	}
	return rig{index.deposit, index.overflow.Load}
}

// namedBuilder is a wrong builder that a rule must refuse.
type namedBuilder struct {
	name  string
	build builder
}

// indexRule is one rule of an index. It returns what it saw wrong.
type indexRule func(t testing.TB, build builder) error

// proves runs a rule against the real index, which must pass it, and
// against each planted wrong builder, each of which must fail it.
func proves(t *testing.T, rule indexRule, wrong ...namedBuilder) {
	t.Helper()
	if err := rule(t, trueIndex); err != nil {
		t.Errorf("strokeIndex: %v", err)
	}
	for _, bad := range wrong {
		if rule(t, bad.build) == nil {
			t.Errorf("planted %q was not caught", bad.name)
		}
	}
}

// reshaped plants a wrong builder: the real index over strokes changed.
func reshaped(name string, change func([]stroke) []stroke) namedBuilder {
	return namedBuilder{name, func(t testing.TB, strokes []stroke, b brush,
		c composer, facing float64) rig {
		return trueIndex(t, change(cloned(strokes)), b, c, facing)
	}}
}

// cloned copies strokes and their paths, so a change leaves the original.
func cloned(strokes []stroke) []stroke {
	out := slices.Clone(strokes)
	for i := range out {
		out[i].path = slices.Clone(out[i].path)
	}
	return out
}

// widened is a change that scales every radius.
func widened(by float64) func([]stroke) []stroke {
	return func(strokes []stroke) []stroke {
		for i := range strokes {
			strokes[i].radius *= by
		}
		return strokes
	}
}

// reversed is a change that draws the strokes in the other order.
func reversed(strokes []stroke) []stroke {
	slices.Reverse(strokes)
	return strokes
}

// capsuleHolds is whether a point is within radius of the segment from a to
// b, worked out here and not by the code under test.
func capsuleHolds(p, a, b maths.Vec, radius float64) bool {
	along := b.Sub(a)
	long := along.Dot(along)
	share := 0.0
	if long > 0 {
		share = max(0, min(1, p.Sub(a).Dot(along)/long))
	}
	return p.Sub(a.Add(along.Scale(share))).Len() <= radius
}

// TestOneStrokeCoversItsCapsule proves a stroke on a plane covers every
// point within its radius of its path, the segment's capsule, and no
// other: not the corners of its box, not a point further out.
func TestOneStrokeCoversItsCapsule(t *testing.T) {
	from, to := maths.V(0, 0, 0), maths.V(4, 0, 0)
	strokes := []stroke{lane(1, from, to)}
	rule := func(t testing.TB, build builder) error {
		deposit := build(t, strokes, solid, topmost, 0).deposit
		for x := -2.0; x <= 6; x += probeStep {
			for z := -2.0; z <= 2; z += probeStep {
				point := maths.V(x+probeSkew, 0, z+probeSkew)
				covered := deposit(hitAt(point, upward)).Cover > 0
				if want := capsuleHolds(point, from, to, 1); covered != want {
					return fmt.Errorf("%v covered %v, the capsule says %v",
						point, covered, want)
				}
			}
		}
		return nil
	}
	boxed := namedBuilder{"the box", func(_ testing.TB, strokes []stroke, _ brush,
		_ composer, _ float64) rig {
		deposit := func(query trace.HandQuery) trace.Deposit {
			local := query.Hit.Anchor.Local
			box := maths.SegmentBox(from, to, strokes[0].radius)
			if local.X >= box.Min.X && local.X <= box.Max.X &&
				local.Z >= box.Min.Z && local.Z <= box.Max.Z {
				return trace.Deposit{Cover: 1}
			}
			return trace.Deposit{}
		}
		return rig{deposit, func() uint64 { return 0 }}
	}}
	proves(t, rule, reshaped("too narrow", widened(0.5)),
		reshaped("too wide", widened(1.5)), boxed)
}

// watcher is a brush that remembers every footprint it was asked about.
type watcher struct{ asked []footprint }

// brush lays a full, thick mark and remembers where.
func (w *watcher) brush(f footprint) mark {
	w.asked = append(w.asked, f)
	return mark{cover: 1, thickness: 1}
}

// perSegment is a change that makes each segment of a path its own stroke.
func perSegment(strokes []stroke) []stroke {
	var out []stroke
	for _, whole := range strokes {
		for i := 1; i < len(whole.path); i++ {
			piece := whole
			piece.path = []maths.Vec{whole.path[i-1], whole.path[i]}
			out = append(out, piece)
		}
	}
	return out
}

// TestABendBackDepositsOnce proves a path that doubles back over a point
// is asked of the brush once, at the segment nearest the point, and lays
// its thickness once.
func TestABendBackDepositsOnce(t *testing.T) {
	const total = 8.6 // the path's length: 4, 0.6 and 4
	path := []maths.Vec{maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(4, 0, 0.6),
		maths.V(0, 0, 0.6)}
	strokes := []stroke{lane(1, path...)}
	probes := []struct{ at, along, across float64 }{
		{0.1, 2 / total, -0.1}, {0.5, (4.6 + 2) / total, -0.1},
	}
	rule := func(t testing.TB, build builder) error {
		for _, probe := range probes {
			seen := &watcher{}
			deposit := build(t, strokes, seen.brush, glaze, 0).deposit
			laid := deposit(onFloor(2, probe.at))
			if len(seen.asked) != 1 {
				return fmt.Errorf("at z %v the brush was asked %d times",
					probe.at, len(seen.asked))
			}
			f := seen.asked[0]
			if math.Abs(f.along-probe.along) > tolerance ||
				math.Abs(f.across-probe.across) > tolerance {
				return fmt.Errorf("at z %v along %v across %v, want %v and %v",
					probe.at, f.along, f.across, probe.along, probe.across)
			}
			if laid.Thickness != 1 {
				return fmt.Errorf("thickness %v, want 1", laid.Thickness)
			}
		}
		return nil
	}
	proves(t, rule, reshaped("a deposit for each segment", perSegment))
}

// collinear is a stroke along x from nought to four through count points.
func collinear(count int) stroke {
	points := make([]maths.Vec, count)
	for i := range points {
		points[i] = maths.V(4*float64(i)/float64(count-1), 0, 0)
	}
	return lane(1, points...)
}

// TestCollinearSegmentsCoverTheSame proves the same stroke as one segment
// or as a hundred collinear ones gives the same footprint at every point.
func TestCollinearSegmentsCoverTheSame(t *testing.T) {
	rule := func(t testing.TB, build builder) error {
		one := build(t, []stroke{collinear(2)}, ruler, echo, 0).deposit
		many := build(t, []stroke{collinear(101)}, ruler, echo, 0).deposit
		for x := -2.0; x <= 6; x += probeStep {
			for z := -1.5; z <= 1.5; z += probeStep {
				query := onFloor(x+probeSkew, z+probeSkew)
				a, b := one(query), many(query)
				if a.Cover != b.Cover ||
					math.Abs(a.Thickness-b.Thickness) > tolerance ||
					math.Abs(a.Height-b.Height) > tolerance ||
					math.Abs(a.Scatter.R-b.Scatter.R) > tolerance {
					return fmt.Errorf("at %v one segment gives %+v, many %+v",
						query.Hit.Anchor.Local, a, b)
				}
			}
		}
		return nil
	}
	bent := reshaped("bent in the middle", func(strokes []stroke) []stroke {
		for i := range strokes {
			if middle := len(strokes[i].path) / 2; middle > 1 {
				strokes[i].path[middle].Z += 0.05
			}
		}
		return strokes
	})
	short := reshaped("one segment short", func(strokes []stroke) []stroke {
		for i := range strokes {
			if len(strokes[i].path) > 2 {
				strokes[i].path = strokes[i].path[:len(strokes[i].path)-1]
			}
		}
		return strokes
	})
	proves(t, rule, bent, short)
}

// TestAStrokePaintsItsFrontNotItsBack proves a stroke on a thin trunk,
// wider than the trunk is thick, paints the face it was planned on and not
// the face behind it, and that the guard falls at its cosine.
func TestAStrokePaintsItsFrontNotItsBack(t *testing.T) {
	const limit = 0.5 // a facing guard of sixty degrees
	front := lane(2, maths.V(0, 0, 0), maths.V(4, 0, 0))
	front.facing = frontward
	tilted := func(degrees float64) maths.Vec {
		sin, cos := math.Sincos(degrees * angleDegrees)
		return maths.V(sin, 0, cos)
	}
	cases := []struct {
		name   string
		point  maths.Vec
		normal maths.Vec
		paints bool
	}{
		{"the front", maths.V(2, 0, 0), frontward, true},
		{"the back", maths.V(2, 0, -0.1), frontward.Neg(), false},
		{"inside the limit", maths.V(2, 0, 0.1), tilted(59), true},
		{"outside the limit", maths.V(2, 0, 0.1), tilted(61), false},
	}
	rule := func(t testing.TB, build builder) error {
		deposit := build(t, []stroke{front}, solid, topmost, limit).deposit
		for _, c := range cases {
			if got := deposit(hitAt(c.point, c.normal)).Cover > 0; got != c.paints {
				return fmt.Errorf("%s painted %v, want %v", c.name, got, c.paints)
			}
		}
		return nil
	}
	unguarded := namedBuilder{"no guard", func(t testing.TB, s []stroke, b brush,
		c composer, _ float64) rig {
		return trueIndex(t, s, b, c, -1)
	}}
	lax := namedBuilder{"a guard at the back", func(t testing.TB, s []stroke,
		b brush, c composer, _ float64) rig {
		return trueIndex(t, s, b, c, -limit)
	}}
	proves(t, rule, unguarded, lax)
}

// TestTheLaterStrokeLiesOnTop proves strokes are composed in draw order,
// the first drawn first: with opaque paint the last stroke's colour shows
// where two meet, and each shows alone where it is alone.
func TestTheLaterStrokeLiesOnTop(t *testing.T) {
	red, blue := maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	first := lane(1, maths.V(0, 0, 0), maths.V(4, 0, 0))
	first.paint.reflectance = red
	second := lane(1, maths.V(1, 0, 0.3), maths.V(5, 0, 0.3))
	second.paint.reflectance = blue
	where := []struct {
		x, z float64
		wins [2]maths.Light // by the order: first then second, second then first
	}{
		{2, 0.1, [2]maths.Light{blue, red}},
		{-0.5, 0, [2]maths.Light{red, red}},
		{5.5, 0.3, [2]maths.Light{blue, blue}},
	}
	rule := func(t testing.TB, build builder) error {
		for order, strokes := range [][]stroke{{first, second}, {second, first}} {
			deposit := build(t, strokes, solid, topmost, 0).deposit
			for _, place := range where {
				got := deposit(onFloor(place.x, place.z)).Reflectance
				if want := place.wins[order]; got != want {
					return fmt.Errorf("order %d at %v: %v, want %v", order,
						place.x, got, want)
				}
			}
		}
		return nil
	}
	under := namedBuilder{"the first drawn on top", func(t testing.TB, s []stroke,
		b brush, c composer, facing float64) rig {
		return trueIndex(t, s, b, firstWins(c), facing)
	}}
	proves(t, rule, reshaped("drawn in reverse", reversed), under)
}

// scatter is count strokes on the plane in a square of the given side, each
// a walk of four places, numbered in draw order from one through the first
// channel of its layer's absorption, which tally reads.
func scatter(count int, side float64, seed uint64) []stroke {
	dice := rand.New(rand.NewPCG(seed, seed+1))
	strokes := make([]stroke, count)
	for i := range strokes {
		at := maths.V(dice.Float64()*side, 0, dice.Float64()*side)
		path := []maths.Vec{at}
		for range 3 {
			angle := dice.Float64() * 2 * math.Pi
			sin, cos := math.Sincos(angle)
			at = at.Add(maths.V(cos, 0, sin))
			path = append(path, at)
		}
		strokes[i] = lane(0.4+0.4*dice.Float64(), path...)
		strokes[i].paint.absorption = maths.RGB(float64(i+1), 0, 0)
	}
	return strokes
}

// brute composes the strokes covering a point, in draw order, by a scan of
// every stroke and every segment of it.
func brute(strokes []stroke, c composer, point maths.Vec) trace.Deposit {
	var film trace.Deposit
	for _, s := range strokes {
		for i := 1; i < len(s.path); i++ {
			if capsuleHolds(point, s.path[i-1], s.path[i], s.radius) {
				film = c(film, s.paint, mark{cover: 1, thickness: 1})
				break
			}
		}
	}
	return film
}

// TestTheIndexAgreesWithAScanOfEveryStroke proves that over many strokes the
// index composes just the strokes a scan of all of them finds, in the same
// order.
func TestTheIndexAgreesWithAScanOfEveryStroke(t *testing.T) {
	const side, probes = 12.0, 400
	strokes := scatter(150, side, 3)
	dice := rand.New(rand.NewPCG(5, 6))
	rule := func(t testing.TB, build builder) error {
		deposit := build(t, strokes, solid, tally, 0).deposit
		for range probes {
			point := maths.V(dice.Float64()*side, 0, dice.Float64()*side)
			want := brute(strokes, tally, point)
			if want.Scatter.R > maxOverlap {
				return fmt.Errorf("the probe at %v has too many strokes", point)
			}
			if got := deposit(hitAt(point, upward)); got != want {
				return fmt.Errorf("at %v got %+v, a scan gives %+v", point, got, want)
			}
		}
		return nil
	}
	proves(t, rule, reshaped("drawn in reverse", reversed),
		reshaped("too narrow", widened(0.8)))
}

// TestAStrokeNeverPaintsAnotherSurface proves a stroke paints only hits of
// its own surface, and a hit that is no object point of a surface, or is
// the sky, gets nothing.
func TestAStrokeNeverPaintsAnotherSurface(t *testing.T) {
	near := lane(1, maths.V(0, 0, 0), maths.V(4, 0, 0))
	far := lane(1, maths.V(10, 0, 0), maths.V(14, 0, 0))
	far.surface = otherSurface
	onto := func(query trace.HandQuery, id trace.SurfaceID) trace.HandQuery {
		query.Hit.Anchor.SurfaceID = id
		return query
	}
	sky := onFloor(2, 0)
	sky.Hit.Kind = trace.HitSky
	uv := onFloor(2, 0)
	uv.Hit.Anchor.Kind = trace.AnchorSurfaceUV
	cases := []struct {
		name   string
		query  trace.HandQuery
		paints bool
	}{
		{"its own surface", onFloor(2, 0), true},
		{"the other's own", onto(onFloor(12, 0), otherSurface), true},
		{"the other's place on the first", onFloor(12, 0), false},
		{"the first's place on the other", onto(onFloor(2, 0), otherSurface), false},
		{"a surface with no strokes", onto(onFloor(2, 0), 99), false},
		{"the sky", sky, false},
		{"no object point", uv, false},
	}
	rule := func(t testing.TB, build builder) error {
		deposit := build(t, []stroke{near, far}, solid, topmost, 0).deposit
		for _, c := range cases {
			if got := deposit(c.query).Cover > 0; got != c.paints {
				return fmt.Errorf("%s painted %v, want %v", c.name, got, c.paints)
			}
		}
		return nil
	}
	proves(t, rule, reshaped("one surface for all", func(s []stroke) []stroke {
		for i := range s {
			s[i].surface = paintedSurface
		}
		return s
	}))
}

// buildAsk is everything newStrokeIndex takes.
type buildAsk struct {
	strokes     []stroke
	brush       brush
	compose     composer
	facing, cov float64
}

// goodAsk is an ask the index accepts.
func goodAsk() buildAsk {
	return buildAsk{strokes: []stroke{lane(1, maths.V(0, 0, 0), maths.V(1, 0, 0))},
		brush: solid, compose: topmost, facing: 0, cov: 1}
}

// build asks for the index of an ask.
func (r buildAsk) build() error {
	_, err := newStrokeIndex(r.strokes, r.brush, r.compose, r.facing, r.cov)
	return err
}

// refusal is one way a request is bad, the words its error holds, and how
// to mend just that one way.
type refusal struct {
	name, words string
	spoil, mend func(*buildAsk)
}

// field makes a refusal of one stroke field.
func field(name, words string, spoil, mend func(*stroke)) refusal {
	return refusal{name, words,
		func(r *buildAsk) { spoil(&r.strokes[0]) },
		func(r *buildAsk) { mend(&r.strokes[0]) }}
}

// TestEachBadStrokeIsRefused proves each way a request can be bad is
// refused with its own error, and that the request with only that one way
// mended is accepted: the refusal is for that reason alone.
func TestEachBadStrokeIsRefused(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	var cases []refusal
	for name, v := range map[string]float64{"radius zero": 0,
		"radius below": -1, "radius NaN": nan, "radius Inf": inf} {
		cases = append(cases, field(name, "radius",
			func(s *stroke) { s.radius = v }, func(s *stroke) { s.radius = 1 }))
	}
	for name, v := range map[string]float64{"scale below": -1, "scale NaN": nan,
		"scale Inf": inf} {
		cases = append(cases, field(name, "scale",
			func(s *stroke) { s.scale = v }, func(s *stroke) { s.scale = 0 }))
	}
	for name, v := range map[string]maths.Vec{"facing zero": {},
		"facing long": maths.V(0, 2, 0), "facing NaN": maths.V(nan, 0, 0)} {
		cases = append(cases, field(name, "facing",
			func(s *stroke) { s.facing = v },
			func(s *stroke) { s.facing = upward }))
	}
	for name, v := range map[string]float64{"opacity zero": 0,
		"opacity over": 1.5, "opacity below": -0.5, "opacity NaN": nan} {
		cases = append(cases, field(name, "opacity",
			func(s *stroke) { s.opacity = v }, func(s *stroke) { s.opacity = 1 }))
	}
	for name, v := range map[string]maths.Vec{"point NaN": maths.V(nan, 0, 0),
		"point Inf": maths.V(0, inf, 0)} {
		cases = append(cases, field(name, "path point 1",
			func(s *stroke) { s.path[1] = v },
			func(s *stroke) { s.path[1] = maths.V(1, 0, 0) }))
	}
	cases = append(cases, field("empty path", "path is empty",
		func(s *stroke) { s.path = nil },
		func(s *stroke) { s.path = []maths.Vec{{}} }))
	cases = append(cases, settingRefusals(nan)...)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := goodAsk()
			c.spoil(&r)
			if err := r.build(); err == nil || !strings.Contains(err.Error(), c.words) {
				t.Errorf("refused with %v, want an error holding %q", err, c.words)
			}
			c.mend(&r)
			if err := r.build(); err != nil {
				t.Errorf("mended, still refused: %v", err)
			}
		})
	}
}

// settingRefusals are the refusals of the index's own settings, and of a
// stroke other than the first, which the error must name.
func settingRefusals(nan float64) []refusal {
	set := func(name, words string, spoil, mend func(*buildAsk)) refusal {
		return refusal{name, words, spoil, mend}
	}
	return []refusal{
		set("no brush", "brush", func(r *buildAsk) { r.brush = nil },
			func(r *buildAsk) { r.brush = solid }),
		set("no composer", "composer", func(r *buildAsk) { r.compose = nil },
			func(r *buildAsk) { r.compose = topmost }),
		set("limit over", "cosine", func(r *buildAsk) { r.facing = 2 },
			func(r *buildAsk) { r.facing = 0 }),
		set("limit below", "cosine", func(r *buildAsk) { r.facing = -2 },
			func(r *buildAsk) { r.facing = 0 }),
		set("limit NaN", "cosine", func(r *buildAsk) { r.facing = nan },
			func(r *buildAsk) { r.facing = 0 }),
		set("cover below", "cover", func(r *buildAsk) { r.cov = -0.1 },
			func(r *buildAsk) { r.cov = 1 }),
		set("cover over", "cover", func(r *buildAsk) { r.cov = 1.5 },
			func(r *buildAsk) { r.cov = 1 }),
		set("cover NaN", "cover", func(r *buildAsk) { r.cov = nan },
			func(r *buildAsk) { r.cov = 1 }),
		set("the second stroke", "stroke 1:", func(r *buildAsk) {
			bad := lane(0, maths.V(0, 0, 0))
			r.strokes = append(r.strokes, bad)
		}, func(r *buildAsk) { r.strokes = r.strokes[:1] }),
	}
}

// TestTooManySegmentsAreRefused proves the count a thirty-two bit index
// cannot hold is refused, and the largest it can is not.
func TestTooManySegmentsAreRefused(t *testing.T) {
	if err := checkSegments(maxSegments); err != nil {
		t.Errorf("the most segments refused: %v", err)
	}
	if err := checkSegments(maxSegments + 1); err == nil {
		t.Errorf("one more than the most was accepted")
	}
}

// pile is count strokes that all cover the point (0.5, 0), numbered in draw
// order from one, each a path of three segments that differs from the rest.
func pile(count int) []stroke {
	strokes := make([]stroke, count)
	for i := range strokes {
		shift := 0.01 * float64(i)
		strokes[i] = lane(1, maths.V(-1+shift, 0, 0), maths.V(0.5, 0, shift),
			maths.V(1, 0, -shift), maths.V(2, 0, 0))
		strokes[i].paint.absorption = maths.RGB(float64(i+1), 0, 0)
		strokes[i].seed = uint64(i + 1)
	}
	return strokes
}

// kept is what tally holds after composing the strokes numbered first to
// last: how many, their sum, the sum of squares, and none out of order.
func kept(first, last int) (count, sum, squares float64) {
	for number := first; number <= last; number++ {
		count++
		sum += float64(number)
		squares += float64(number * number)
	}
	return count, sum, squares
}

// overflowed is what a rule says of overflow with a pile of this many.
func overflowed(t testing.TB, build builder, count int) (trace.Deposit, uint64) {
	t.Helper()
	r := build(t, pile(count), solid, tally, 0)
	return r.deposit(onFloor(0.5, 0)), r.overflow()
}

// TestMoreThanMaxOverlapKeepsTheLatestAndCountsOverflow proves that when
// more than maxOverlap strokes meet, the latest maxOverlap are composed in
// draw order, and the point is counted once; at maxOverlap exactly, no
// point is counted.
func TestMoreThanMaxOverlapKeepsTheLatestAndCountsOverflow(t *testing.T) {
	rule := func(t testing.TB, build builder) error {
		got, count := overflowed(t, build, pileSize)
		many, sum, squares := kept(pileSize-maxOverlap+1, pileSize)
		if got.Scatter.R != many || got.Thickness != sum ||
			got.Absorption.G != squares || got.Reflectance.R != pileSize ||
			got.Scatter.G != 0 {
			return fmt.Errorf("kept %+v, want %v strokes summing %v", got, many, sum)
		}
		if count != 1 {
			return fmt.Errorf("overflow %d for one point, want 1", count)
		}
		if _, count := overflowed(t, build, maxOverlap); count != 0 {
			return fmt.Errorf("overflow %d with %d strokes, want 0", count, maxOverlap)
		}
		if _, count := overflowed(t, build, maxOverlap+1); count != 1 {
			return fmt.Errorf("overflow %d with one over, want 1", count)
		}
		return nil
	}
	earliest := reshaped("the earliest kept", func(s []stroke) []stroke {
		return s[:min(len(s), maxOverlap)]
	})
	proves(t, rule, earliest, reshaped("drawn in reverse", reversed))
}

// firstVisited is a wrong deposit: it keeps the first maxOverlap strokes the
// tree visits, and not the latest.
func firstVisited(index *strokeIndex, query trace.HandQuery) trace.Deposit {
	tree, _ := index.treeFor(query)
	local, normal := query.Hit.Anchor.Local, query.Hit.LocalNormal
	var covering gathered
	var stack [treeStack]int32
	_ = tree.tree.Containing([3]float64{local.X, local.Y, local.Z}, stack[:],
		func(leaf int32) bool {
			one := index.segments[tree.first+leaf]
			if covering.count < maxOverlap && index.reaches(one, local, normal) &&
				!slices.Contains(covering.ids[:covering.count], one.stroke) {
				covering.ids[covering.count] = one.stroke
				covering.count++
			}
			return true
		})
	return index.lay(&covering, query.Hit)
}

// TestOverflowDoesNotDependOnSegmentOrder proves the same strokes, with
// their segments given to the tree in any order, give the same deposit and
// the same overflow, though the tree is another tree and walks them in
// another order.
func TestOverflowDoesNotDependOnSegmentOrder(t *testing.T) {
	const shuffles = 12
	strokes := pile(pileSize)
	reference, err := newStrokeIndex(strokes, solid, tally, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := reference.deposit(onFloor(0.5, 0))
	rule := func(deposit func(*strokeIndex, trace.HandQuery) trace.Deposit) error {
		for seed := range uint64(shuffles) {
			cut := segmentsOf(strokes)
			dice := rand.New(rand.NewPCG(seed, 9))
			dice.Shuffle(len(cut), func(i, k int) { cut[i], cut[k] = cut[k], cut[i] })
			index, err := indexOver(strokes, cut, solid, tally, 0, 1)
			if err != nil {
				return err
			}
			if got := deposit(index, onFloor(0.5, 0)); got != want {
				return fmt.Errorf("shuffle %d: %+v, want %+v", seed, got, want)
			}
		}
		return nil
	}
	if err := rule((*strokeIndex).deposit); err != nil {
		t.Errorf("strokeIndex: %v", err)
	}
	if rule(firstVisited) == nil {
		t.Errorf("planted %q was not caught", "the first visited")
	}
}

// lossy is a wrong counter: it reads and writes the count as two steps, so
// workers lose each other's increments, though no write races.
type lossy struct{ count atomic.Uint64 }

// add counts one the wrong way.
func (l *lossy) add() {
	seen := l.count.Load()
	runtime.Gosched()
	l.count.Store(seen + 1)
}

// TestTheIndexIsSharedUnderRace proves many workers asking one index get
// the answers a lone worker gets, and that the overflow they count is the
// sum of theirs. Run it under -race.
func TestTheIndexIsSharedUnderRace(t *testing.T) {
	const side = 12.0
	scattered := scatter(150, side, 11)
	rule := func(t testing.TB, build builder) error {
		overflowing := build(t, pile(pileSize), solid, tally, 0)
		wide := build(t, scattered, solid, tally, 0)
		var failures atomic.Uint64
		var group sync.WaitGroup
		for worker := range workers {
			group.Add(1)
			go func() {
				defer group.Done()
				dice := rand.New(rand.NewPCG(uint64(worker), 1))
				for range hitsPerWorker {
					point := maths.V(dice.Float64()*side, 0, dice.Float64()*side)
					if wide.deposit(hitAt(point, upward)) !=
						brute(scattered, tally, point) {
						failures.Add(1)
					}
					overflowing.deposit(onFloor(0.5, 0))
				}
			}()
		}
		group.Wait()
		if failures.Load() != 0 {
			return fmt.Errorf("%d answers differ from a lone worker's", failures.Load())
		}
		if got := overflowing.overflow(); got != workers*hitsPerWorker {
			return fmt.Errorf("overflow %d, want %d", got, workers*hitsPerWorker)
		}
		return nil
	}
	counting := namedBuilder{"a counter that loses", func(t testing.TB,
		s []stroke, b brush, c composer, facing float64) rig {
		inner := trueIndex(t, s, b, c, facing)
		var count lossy
		return rig{func(query trace.HandQuery) trace.Deposit {
			if got := inner.deposit(query); got.Scatter.R > maxOverlap-1 {
				count.add()
				return got
			}
			return inner.deposit(query)
		}, count.count.Load}
	}}
	proves(t, rule, counting)
}

// depositSink keeps a benchmark's deposits from being optimised away.
var depositSink trace.Deposit

// allocationSink makes a wrong deposit's allocation reach the heap.
var allocationSink []int

// TestDepositAllocatesNothing proves a hit allocates nothing, whether a few
// strokes cover it or more than maxOverlap.
func TestDepositAllocatesNothing(t *testing.T) {
	brushed := watercolorBrush(0.5, 0.5, 1, 0.5, 1, 0.5)
	rule := func(t testing.TB, build builder) error {
		for _, count := range []int{1, 5, pileSize} {
			deposit := build(t, pile(count), brushed, glaze, 0).deposit
			query := onFloor(0.5, 0)
			if got := testing.AllocsPerRun(200, func() {
				depositSink = deposit(query)
			}); got != 0 {
				return fmt.Errorf("%v allocations a hit over %d strokes", got, count)
			}
		}
		return nil
	}
	allocating := namedBuilder{"a deposit that allocates", func(t testing.TB,
		s []stroke, b brush, c composer, facing float64) rig {
		inner := trueIndex(t, s, b, c, facing)
		return rig{func(query trace.HandQuery) trace.Deposit {
			allocationSink = make([]int, 1)
			return inner.deposit(query)
		}, inner.overflow}
	}}
	proves(t, rule, allocating)
}

// TestToothIsWorkedOutOnceAtTheHit proves every stroke over a hit gets the
// surface's grain at that hit, from toothAt, and the same grain.
func TestToothIsWorkedOutOnceAtTheHit(t *testing.T) {
	rule := func(t testing.TB, build builder) error {
		var asked []footprint
		spy := func(f footprint) mark {
			asked = append(asked, f)
			return mark{cover: 1, thickness: 1}
		}
		// The point is off the lattice, where the noise is zero.
		build(t, pile(3), spy, glaze, 0).deposit(onFloor(0.513, 0.271))
		if len(asked) != 3 {
			return fmt.Errorf("%d strokes asked, want 3", len(asked))
		}
		for _, f := range asked {
			if f.tooth != toothAt(f.local) || f.tooth != asked[0].tooth {
				return fmt.Errorf("tooth %v at %v, toothAt says %v", f.tooth,
					f.local, toothAt(f.local))
			}
		}
		return nil
	}
	numb := namedBuilder{"no tooth", func(t testing.TB, s []stroke, b brush,
		c composer, facing float64) rig {
		return trueIndex(t, s, func(f footprint) mark {
			f.tooth = 0
			return b(f)
		}, c, facing)
	}}
	byStroke := namedBuilder{"tooth by stroke", func(t testing.TB, s []stroke,
		b brush, c composer, facing float64) rig {
		return trueIndex(t, s, func(f footprint) mark {
			f.tooth = toothAt(maths.V(float64(f.seed), 1, 1))
			return b(f)
		}, c, facing)
	}}
	proves(t, rule, numb, byStroke)
}

// TestTheHandsCoverAndAStrokesOpacityScaleTheFilm proves cover scales the
// film's cover and cover nought gives the empty deposit, and a stroke's
// opacity scales what it lays.
func TestTheHandsCoverAndAStrokesOpacityScaleTheFilm(t *testing.T) {
	half := lane(1, maths.V(0, 0, 0), maths.V(4, 0, 0))
	half.opacity = 0.5
	query := onFloor(2, 0)
	for _, cover := range []float64{0, 0.25, 1} {
		index, err := newStrokeIndex([]stroke{half}, solid, glaze, 0, cover)
		if err != nil {
			t.Fatal(err)
		}
		got := index.deposit(query)
		if want := 0.5 * cover; got.Cover != want {
			t.Errorf("cover %v gave %v, want %v", cover, got.Cover, want)
		}
		if cover == 0 && !reflect.DeepEqual(got, trace.Deposit{}) {
			t.Errorf("cover 0 gave %+v, want the empty deposit", got)
		}
	}
	wrong, err := newStrokeIndex([]stroke{half}, solid, glaze, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if wrong.deposit(query).Cover == 0.25*0.5 {
		t.Errorf("planted index of cover 1 gave a quarter")
	}
}

// TestWithinSaysWhenAStrokeIsNotThere proves a stroke has no footprint at a
// point beyond its radius, or on a face turned away, or at no number.
func TestWithinSaysWhenAStrokeIsNotThere(t *testing.T) {
	index, err := newStrokeIndex([]stroke{lane(1, maths.V(0, 0, 0),
		maths.V(4, 0, 0))}, solid, topmost, 0.5, 1)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		at, normal maths.Vec
		found      bool
	}{
		"on it":         {maths.V(2, 0, 0), upward, true},
		"beyond it":     {maths.V(2, 0, 1.5), upward, false},
		"turned away":   {maths.V(2, 0, 0), upward.Neg(), false},
		"no point":      {maths.V(math.NaN(), 0, 0), upward, false},
		"no normal":     {maths.V(2, 0, 0), maths.V(math.NaN(), 0, 0), false},
		"past the end":  {maths.V(5.5, 0, 0), upward, false},
		"round the end": {maths.V(4.5, 0, 0), upward, true},
	}
	for name, c := range cases {
		if _, found := index.within(0, c.at, c.normal); found != c.found {
			t.Errorf("%s: found %v, want %v", name, found, c.found)
		}
		if got := index.deposit(hitAt(c.at, c.normal)).Cover > 0; got != c.found {
			t.Errorf("%s: deposit painted %v, want %v", name, got, c.found)
		}
	}
}

// scrape is the value the metrics endpoint gives for a name, and whether it
// gives one.
func scrape(name string) (float64, bool) {
	recorded := httptest.NewRecorder()
	observability.Handler().ServeHTTP(recorded,
		httptest.NewRequest("GET", "/metrics", nil))
	for _, line := range strings.Split(recorded.Body.String(), "\n") {
		if value, found := strings.CutPrefix(line, name+" "); found {
			number, err := strconv.ParseFloat(value, 64)
			return number, err == nil
		}
	}
	return 0, false
}

// TestOverflowIsReportedAsOneMetric proves slayer_paint_overflow_total is
// the total of every index's overflow, however many hands are prepared,
// as a film prepares one each frame. The registry keeps the first sample
// of a name in a map's order, so a collector per index would report one
// index's count, chosen at random, never the total.
func TestOverflowIsReportedAsOneMetric(t *testing.T) {
	const hits = 3
	for range hits {
		observeOverflow()
	}
	before, found := scrape(paintOverflowTotal)
	if !found {
		t.Fatal("the overflow metric is not reported")
	}
	for range 2 {
		index, err := newStrokeIndex(pile(pileSize), solid, tally, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		for range hits {
			index.deposit(onFloor(0.5, 0))
		}
	}
	if got, _ := scrape(paintOverflowTotal); got != before+2*hits {
		t.Errorf("the metric is %v, want %v: every index's overflow counts",
			got, before+2*hits)
	}
}

// benchDeposit is a benchmark of deposit over this many strokes on one
// surface, spread so that a hit meets about three of them whatever the
// count.
func benchDeposit(b *testing.B, count int) {
	const (
		perHit     = 3.0  // strokes a hit meets on average
		strokeArea = 5.7  // the area one stroke covers, in square units, about
		spread     = 4096 // queries the benchmark cycles through
		minSide    = 4.0
	)
	side := max(minSide, math.Sqrt(float64(count)*strokeArea/perHit))
	brushed := watercolorBrush(softHardness, softSplay, softDensity, softRim, 1,
		softWobble)
	index, err := newStrokeIndex(scatter(count, side, 1), brushed, glaze, 0, 1)
	if err != nil {
		b.Fatal(err)
	}
	dice := rand.New(rand.NewPCG(2, 3))
	queries := make([]trace.HandQuery, spread)
	covered := 0
	for i := range queries {
		queries[i] = onFloor(dice.Float64()*side, dice.Float64()*side)
		if index.deposit(queries[i]).Cover > 0 {
			covered++
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		depositSink = index.deposit(queries[i%spread])
	}
	b.ReportMetric(float64(covered)/spread, "covered/hit")
}

// BenchmarkDeposit is one hit, over 1, 100 and 10,000 strokes on one
// surface.
func BenchmarkDeposit(b *testing.B) {
	for _, count := range []int{1, 100, 10000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) { benchDeposit(b, count) })
	}
}
