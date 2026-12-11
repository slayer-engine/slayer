package authoring_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/authoring"
)

func constructionFixture() authoring.Construction {
	return authoring.Construction{
		Version: authoring.ConstructionVersion,
		World:   "test",
		Epoch:   authoring.Epoch{Label: "Observation epoch", TickUnit: "second"},
		Entities: map[authoring.EntityPath]authoring.ScopedEntity{
			"galaxy":         {Kind: "galaxy", Scale: vaults.ScaleGalaxy},
			"galaxy/a":       {Kind: "system", Scale: vaults.ScaleLocallyBoundSystem},
			"galaxy/b":       {Kind: "system", Scale: vaults.ScaleLocallyBoundSystem},
			"galaxy/a/scope": {Kind: "telescope", Scale: vaults.ScaleTerrestrial},
			"galaxy/b/scope": {Kind: "telescope", Scale: vaults.ScaleTerrestrial},
		},
		Relations: map[string]authoring.Relation{
			"shortcut": {Kind: authoring.RelationWormhole, From: "galaxy/a", To: "galaxy/b"},
			"baseline": {
				Kind: authoring.RelationReferenceDistance,
				From: "galaxy/a", To: "galaxy/b",
				Distance: &authoring.Distance{Value: 90000, Unit: authoring.DistanceLightYears},
			},
		},
		Recipes: map[string]authoring.Recipe{
			"stars": {Kind: "field", Version: "1.1", Parent: "galaxy", Parameters: map[string]string{"distribution": "counted"}},
		},
		Pins: map[string]authoring.EntityPath{"viewpoint": "galaxy/a/scope"},
		Views: map[string]authoring.ViewIntent{
			"pointing": {Anchor: "galaxy/a/scope", Target: "galaxy/b/scope", LightPath: authoring.LightPathDirect, Tick: -2},
		},
	}
}

// A construction .yaz holds its yaz.yaml alone: a file beside it is
// refused.
func TestConstructionYAZHoldsItsDocumentAlone(t *testing.T) {
	var encoded bytes.Buffer
	if err := authoring.EncodeConstructionYAZ(&encoded, constructionFixture()); err != nil {
		t.Fatal(err)
	}
	listed := forge(t, plain(authoring.DocumentName, plainYAML(t, encoded.Bytes())),
		plain("extra.yaml", []byte("extra")))
	if _, err := authoring.DecodeConstructionYAZ(reading(listed)); err == nil {
		t.Fatal("construction accepted a file beside its document")
	}
}

func TestConstructionCodec(t *testing.T) {
	doc := constructionFixture()
	var first, second, plain bytes.Buffer
	if err := authoring.EncodeConstructionYAZ(&first, doc); err != nil {
		t.Fatal(err)
	}
	decoded, err := authoring.DecodeConstructionYAZ(reading(first.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, decoded) {
		t.Fatalf("YAZ round trip changed the document: %#v", decoded)
	}
	if err := authoring.EncodeConstructionYAZ(&second, decoded); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("construction YAZ bytes changed on re-encoding")
	}
	if _, err := authoring.DecodeYAZ(reading(first.Bytes())); err == nil {
		t.Fatal("the v1 decoder accepted construction data")
	}
	trailing := append(bytes.Clone(first.Bytes()), 0)
	if _, err := authoring.DecodeConstructionYAZ(reading(trailing)); err == nil {
		t.Fatal("construction accepted trailing YAZ bytes")
	}

	if err := authoring.EncodeConstructionYAML(&plain, doc); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []struct{ original, replacement string }{
		{"tick: -2", "tick: -2.1"},
		{"tick: -2", "tick: !!int -2"},
		{"tick: -2", "unexpected: -2"},
		{"tick: -2", "description: missing tick"},
		{"tick: -2", "tick: -2\n        tick: -3"},
		{"world: test", "world: &world test"},
		{"world: test", "world: null"},
		{"world: test", "world: false"},
		{"world: test", "world: test\nextra: unexpected"},
	} {
		t.Run(bad.replacement, func(t *testing.T) {
			if !strings.Contains(plain.String(), bad.original) {
				t.Fatalf("missing fixture field %q", bad.original)
			}
			input := strings.Replace(plain.String(), bad.original, bad.replacement, 1)
			if _, err := authoring.DecodeConstructionYAML(strings.NewReader(input)); err == nil {
				t.Fatalf("accepted invalid YAML %q", input)
			}
		})
	}
}

func TestConstructionScopedIdentity(t *testing.T) {
	doc := constructionFixture()
	galaxy := vaults.Identify(vaults.Scope{World: doc.World}, "galaxy")
	a := vaults.Identify(vaults.Scope{World: doc.World, Parent: galaxy}, "a")
	expected := vaults.Identify(vaults.Scope{World: doc.World, Parent: a}, "scope")
	first, ok := doc.EntityID(doc.Pins["viewpoint"])
	if !ok || first != expected {
		t.Fatalf("got %q, want %q", first, expected)
	}
	other, ok := doc.EntityID("galaxy/b/scope")
	if !ok || first == other {
		t.Fatal("same child key in a different scope lost its own identity")
	}
	seed, ok := doc.RecipeSeed("stars")
	if !ok || seed != vaults.GeneratorSeed(vaults.Scope{World: doc.World, Parent: galaxy}, "stars", "1.1") {
		t.Fatal("recipe seed did not use the containing scope")
	}
	recipe := doc.Recipes["stars"]
	recipe.Version = "2"
	doc.Recipes["stars"] = recipe
	newSeed, ok := doc.RecipeSeed("stars")
	if !ok || seed == newSeed {
		t.Fatal("recipe version did not change seed")
	}
	second, ok := doc.EntityID(doc.Pins["viewpoint"])
	if !ok || second != first {
		t.Fatal("recipe version changed the pinned entity identity")
	}
}

func TestConstructionReferences(t *testing.T) {
	for name, invalidate := range map[string]func(*authoring.Construction){
		"parent": func(d *authoring.Construction) { delete(d.Entities, "galaxy/a") },
		"endpoint": func(d *authoring.Construction) {
			d.Relations["shortcut"] = authoring.Relation{Kind: authoring.RelationWormhole, From: "galaxy/b", To: "galaxy/c"}
		},
		"missing distance": func(d *authoring.Construction) {
			d.Relations["baseline"] = authoring.Relation{Kind: authoring.RelationReferenceDistance, From: "galaxy/a", To: "galaxy/b"}
		},
		"pin": func(d *authoring.Construction) { d.Pins["viewpoint"] = "unknown" },
		"pointing path": func(d *authoring.Construction) {
			d.Views["pointing"] = authoring.ViewIntent{Anchor: "galaxy/a/scope", Target: "galaxy/b/scope"}
		},
		"pointing target": func(d *authoring.Construction) {
			d.Views["pointing"] = authoring.ViewIntent{Anchor: "galaxy/a/scope", Target: "galaxy/c", LightPath: authoring.LightPathDirect}
		},
	} {
		t.Run(name, func(t *testing.T) {
			doc := constructionFixture()
			invalidate(&doc)
			if err := doc.Validate(); err == nil {
				t.Fatal("invalid references passed validation")
			}
		})
	}
}
