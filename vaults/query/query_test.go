package query_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/vaults/query"
)

type directory map[string][]query.Node

func (entries directory) Open(_ context.Context, id string) ([]query.Node, error) {
	children, found := entries[id]
	if !found {
		return nil, errors.New("unexpected directory open")
	}
	return children, nil
}

func sphereAt(center maths.Vec, radius float64) query.BoundsAt {
	return func(time.Duration) (query.Sphere, bool) {
		return query.Sphere{Center: center, Radius: radius}, true
	}
}

func TestAViewportKeepsOffscreenContributorsAndFindsNestedOrbiters(t *testing.T) {
	caprica := sphereAt(maths.V(0, 0, -100), 10)
	offscreen := sphereAt(maths.V(80, 0, -100), 1)
	orbit := thing.Orbit{Centre: maths.V(12, 0, -100), Radius: 12, Period: 4 * time.Second}
	moon := func(elapsed time.Duration) (query.Sphere, bool) {
		return query.Sphere{Center: orbit.At(elapsed).Origin, Radius: 1}, true
	}
	roots := []query.Node{{ID: "system", HasChildren: true}}
	entries := directory{
		"system": {
			{ID: "binary", Roles: query.Primary | query.Light, Bounds: offscreen},
			{ID: "comet", Roles: query.Primary | query.Shadow, Bounds: offscreen},
			{ID: "caprica", Roles: query.Primary, Bounds: caprica, HasChildren: true},
			{ID: "unused", HasChildren: true, Descendants: &query.Summary{Roles: query.Primary, Bounds: offscreen}},
		},
		"caprica": {
			{ID: "aurora", Roles: query.Primary, Bounds: caprica},
			{ID: "moons", HasChildren: true},
			{ID: "microdetail", Roles: query.Primary, Bounds: sphereAt(maths.V(0, 0, -100), 0.001), OptionalDetail: true, HasChildren: true},
		},
		"moons":       {{ID: "caprica-moon", Roles: query.Primary, Bounds: moon}},
		"microdetail": {{ID: "detail-child", Roles: query.Global}},
	}
	cone := query.Cone{Forward: maths.ZAxis.Neg(), HalfAngle: 0.15}
	request := query.Request{
		View: cone.Footprint,
		OmitDetail: func(_ query.Node, footprint query.Footprint) bool {
			return footprint.AngularDiameter < 0.001
		},
	}
	want := query.Plan{
		Selected: []query.Selection{
			{ID: "binary", Roles: query.Light},
			{ID: "comet", Roles: query.Shadow},
			{ID: "caprica", Roles: query.Primary},
			{ID: "aurora", Roles: query.Primary},
			{ID: "detail-child", Roles: query.Global},
		},
		Opened: []string{"system", "caprica", "moons", "microdetail"},
	}
	check := func() {
		t.Helper()
		got, err := query.Select(t.Context(), entries, roots, request)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("at %s got %+v, %v, want %+v", request.At, got, err, want)
		}
	}
	check()
	request.At = 2 * time.Second
	want.Selected = append(want.Selected[:4], query.Selection{ID: "caprica-moon", Roles: query.Primary}, want.Selected[4])
	check()
}

func TestOnlyAProofCanPruneTheDescendants(t *testing.T) {
	offscreen := sphereAt(maths.V(50, 0, -100), 1)
	cone := query.Cone{Forward: maths.ZAxis.Neg(), HalfAngle: 0.1}
	request := query.Request{
		View: cone.Footprint,
		Affects: func(role query.Role, _ query.Sphere) bool {
			return role != query.Shadow
		},
	}
	shadow := &query.Summary{Roles: query.Shadow, Bounds: offscreen}
	roots := []query.Node{
		{ID: "shadow", HasChildren: true, Descendants: shadow},
		{ID: "unknown", HasChildren: true, Descendants: &query.Summary{Roles: query.Primary}},
		{ID: "secondary", HasChildren: true, Descendants: &query.Summary{Roles: query.Primary | query.Secondary, Bounds: offscreen}},
	}
	entries := directory{
		"unknown":   {{ID: "unbounded", Roles: query.Primary}},
		"secondary": {{ID: "reflection", Roles: query.Primary | query.Secondary, Bounds: offscreen}},
	}
	got, err := query.Select(t.Context(), entries, roots, request)
	want := query.Plan{
		Selected: []query.Selection{
			{ID: "unbounded", Roles: query.Primary},
			{ID: "reflection", Roles: query.Secondary},
		},
		Opened: []string{"unknown", "secondary"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}

func TestSelectionRefusesRepeatsAndMissingChildren(t *testing.T) {
	root := query.Node{ID: "root", Roles: query.Global, HasChildren: true}
	for _, entries := range []directory{nil, {"root": {root}}} {
		got, err := query.Select(t.Context(), entries, []query.Node{root}, query.Request{})
		if err == nil || !reflect.DeepEqual(got, query.Plan{}) {
			t.Fatalf("got %+v, %v, want an error and empty plan", got, err)
		}
	}
}

func TestConeIncludesTangentAndHandlesUnknown(t *testing.T) {
	cone := query.Cone{Forward: maths.ZAxis, HalfAngle: math.Pi / 4}
	tangent := cone.Footprint(query.Sphere{Center: maths.XAxis, Radius: math.Sqrt(0.5)})
	if !tangent.Known || !tangent.Intersects || math.Abs(tangent.AngularDiameter-math.Pi/2) > 1e-14 {
		t.Fatalf("unexpected tangent footprint %+v", tangent)
	}
	point := cone.Footprint(query.Sphere{Center: maths.XAxis})
	if !point.Known || point.Intersects {
		t.Fatalf("unexpected outside footprint %+v", point)
	}
	unknown := cone.Footprint(query.Sphere{Radius: math.NaN()})
	if unknown.Known {
		t.Fatalf("nonfinite sphere produced a known footprint %+v", unknown)
	}
}
