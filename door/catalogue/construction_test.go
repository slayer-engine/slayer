package catalogue

import (
	_ "embed"
	"errors"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/maths"
)

//go:embed testdata/construction.yaml
var constructionRaw []byte

type constructionContract struct {
	Kind, Detail string
	Seed         uint64
	Faces        int
	Budgets      []struct {
		Limit   int
		Allowed bool
	}
	UnknownKind   string    `yaml:"unknown-kind"`
	UnknownDetail string    `yaml:"unknown-detail"`
	BadDirection  maths.Vec `yaml:"bad-direction"`
}

func readConstruction(test *testing.T) constructionContract {
	test.Helper()
	var data constructionContract
	if err := yamlfile.Read("construction.yaml", constructionRaw,
		&data); err != nil {
		test.Fatal(err)
	}
	return data
}

func TestCatalogueHonoursItsFaceLimitIncludingTheExactBoundary(test *testing.T) {
	data := readConstruction(test)
	plan := defaultPlan(test)
	plan.Seed = data.Seed
	for _, budget := range data.Budgets {
		plan.FaceLimit = budget.Limit
		object, err := plan.construct(entry{Kind: data.Kind}, data.Detail)
		if (err == nil) != budget.Allowed ||
			(object != nil) != budget.Allowed {
			test.Fatal("wrong face-budget decision", budget, object, err)
		}
		if object != nil && object.faces != data.Faces {
			test.Fatal("stored-face inventory changed", object.faces, data.Faces)
		}
	}
}

func TestCataloguePreservesUnknownKindAndDetailContext(test *testing.T) {
	data := readConstruction(test)
	plan := defaultPlan(test)
	object, err := plan.construct(entry{Kind: data.UnknownKind}, data.Detail)
	if object != nil || err == nil ||
		!strings.Contains(err.Error(), data.UnknownKind) {
		test.Fatal("lost the unknown kind", object, err)
	}
	object, err = plan.construct(entry{Kind: data.Kind}, data.UnknownDetail)
	if object != nil || err == nil ||
		!strings.Contains(err.Error(), data.UnknownDetail) {
		test.Fatal("lost the unsupported detail", object, err)
	}
}

func TestCataloguePreservesTheGeometryRefusal(test *testing.T) {
	data := readConstruction(test)
	row, err := manufacture.KindNamed(data.Kind)
	if err != nil {
		test.Fatal(err)
	}
	failed, err := manufacture.MakeWithComplexity(row,
		manufacture.Sow(data.Seed), data.UnknownDetail)
	if err == nil {
		test.Fatal("unsupported detail unexpectedly made geometry")
	}
	_, cause := failed.Things(maths.Local())
	if cause == nil {
		test.Fatal("failed construction exposed a usable source")
	}
	plan := defaultPlan(test)
	object, err := plan.compose(entry{Kind: data.Kind}, failed)
	if object != nil || !errors.Is(err, cause) {
		test.Fatal("replaced the geometry's cause", object, err, cause)
	}
}

func TestCataloguePreservesAnInvalidLampDirection(test *testing.T) {
	data := readConstruction(test)
	plan := defaultPlan(test)
	for index := range plan.Sources {
		plan.Sources[index].Toward = data.BadDirection
	}
	object, err := plan.construct(entry{Kind: data.Kind}, data.Detail)
	if object != nil || !errors.Is(err, emit.ErrDistant) {
		test.Fatal("lost invalid illumination", object, err)
	}
}

func TestCatalogueKeepsTheSameCameraForBasinTreeDetails(t *testing.T) {
	plan := defaultPlan(t)
	plan.Presentation = ""
	plan.Seed = 1
	for _, name := range []string{"yoshino-cherry-bare", "american-elm-autumn"} {
		t.Run(name, func(t *testing.T) {
			card := entry{Kind: name}
			hull, err := plan.construct(card, "hull")
			if err != nil {
				t.Fatal(err)
			}
			quick, err := plan.construct(card, "quick")
			if err != nil {
				t.Fatal(err)
			}
			if hull.bounds != quick.bounds || *hull.eye != *quick.eye {
				t.Error("detail changed the catalogue framing")
			}
			row, err := manufacture.KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			from := manufacture.Sow(plan.Seed)
			made, err := manufacture.MakeWithComplexity(row, from, "quick")
			if err != nil {
				t.Fatal(err)
			}
			if made.Bounds() == quick.bounds {
				t.Error("catalogue framing replaced the measured specimen bounds")
			}
		})
	}
}

func TestBasinTreeCoveFloorMeetsTheSpecimen(t *testing.T) {
	plan := defaultPlan(t)
	plan.Presentation = "cove"
	card := entry{Kind: "yoshino-cherry-bare"}
	tree, err := makeSpecimen(card.Kind, plan.Seed, "quick")
	if err != nil {
		t.Fatal(err)
	}
	frame, err := plan.compose(card, tree)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range frame.world.Things {
		if part.Material.Name == "cove checkerboard" {
			if got, want := part.Shape.Bounds().Min.Y, tree.Bounds().Min.Y; got != want {
				t.Errorf("cove floor = %g, want %g", got, want)
			}
			return
		}
	}
	t.Error("no cove floor")
}
