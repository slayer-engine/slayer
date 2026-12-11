//go:build draw

package catalogue

import (
	_ "embed"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

func TestCatalogueDeclaresEveryKindAndOnlyActualDetails(test *testing.T) {
	menu, err := readMenu()
	if err != nil {
		test.Fatal(err)
	}
	plan := defaultPlan(test)
	for _, entry := range menu.Entries {
		row, err := entry.kind()
		if err != nil {
			test.Fatal(err)
		}
		var first *maths.Box
		for _, detail := range entry.Details {
			object, err := manufacture.MakeWithComplexity(row,
				manufacture.Sow(plan.Seed), detail)
			if err != nil {
				test.Fatal(entry.Kind, detail, err)
			}
			bounds, _ := framingBounds(object)
			if first != nil && *first != bounds {
				test.Fatal("detail moved the physical envelope", entry.Kind)
			}
			first = &bounds
		}
	}
}
