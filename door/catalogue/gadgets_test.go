package catalogue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGadgetsContainsTheEnginesFamily(t *testing.T) {
	menu, err := readMenu()
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{
		"j58", "j58-test-stand", "merlin-v12", "shvetsov-ash-73tk", "napier-deltic",
		"f110", "yj93", "f119", "xa102", "f135",
		"rb26dett", "sr20det", "mazda-13b", "mazda-20b",
		"kuznetsov-nk-12", "desmosedici-stradale", "detroit-diesel-8v-71", "wide-v12", "wide-v12-assembled-engine",
	}
	entries, err := menu.selectEntries(kinds)
	if err != nil {
		t.Fatal(err)
	}
	var specimenBook book
	for _, entry := range entries {
		specimenBook.Cards = append(specimenBook.Cards, card{Entry: entry, Detail: "quick"})
	}
	directory := t.TempDir()
	if err := specimenBook.write(directory); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `<optgroup label="Gadgets">`) ||
		strings.Count(string(page), `data-group="Gadgets" data-family="Engines" data-detail=`) != len(kinds) {
		t.Fatal("the catalogue did not nest every engine card under Gadgets / Engines")
	}
}

func TestCatalogueResumeMovesOldEngineCardsIntoGadgets(t *testing.T) {
	old := card{Entry: entry{Kind: "j58", Group: "Engines"}, Folder: "j58-quick", Status: renderedStatus}
	prior := book{Cards: []card{old}}
	offered := menu{Entries: []entry{{Kind: "j58", Group: "Gadgets", Family: "Engines"}}}
	var resumed book
	resumed.resume(&prior, &offered, "plan", renderedStatus)
	if len(resumed.Cards) != 1 {
		t.Fatalf("resumed cards = %v", resumed.Cards)
	}
	card := resumed.Cards[0]
	if card.Entry.Group != "Gadgets" || card.Entry.Family != "Engines" ||
		card.Folder != old.Folder || card.Status != old.Status {
		t.Fatalf("resuming lost the categorization or render: %+v", card)
	}
}
