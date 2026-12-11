package door

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/pzm"
)

// catalogueBook is the catalogue package's two-card test book, from
// door's folder.
var catalogueBook = filepath.Join("catalogue", "testdata", "book")

// catalogueTool is a tool with only catalogue on it.
func catalogueTool() *pzm.Tool {
	made := pzm.New("slayer", "catalogue", pzm.Build(""), pzm.Built(""),
		pzm.Who(""), pzm.Sessions(""))
	declareCatalogueAt(made, cataloguing{ctx: context.Background()})
	return made
}

// catalogueRan runs catalogue with the words given.
func catalogueRan(words ...string) ran {
	return running(catalogueTool(), append([]string{"catalogue"},
		words...)...)
}

// TestCatalogueHelpShowsTheVerb checks that the verb's help has its line
// and every word's flags, and that its page, which the help does not
// print, is the verb's own.
func TestCatalogueHelpShowsTheVerb(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), "catalogue", "--help")
	if got.code != nothing {
		t.Fatalf("--help gave %d: %s", got.code, got.wrongSaid)
	}
	if !strings.HasPrefix(catalogueHelp, "# catalogue\n") {
		t.Errorf("the page is not the verb's: %q", catalogueHelp)
	}
	wanted := []string{"slayer catalogue",
		"browse what the manufactory can make"}
	for _, name := range catalogueFlagNames() {
		wanted = append(wanted, "--"+name)
	}
	for _, each := range wanted {
		if !strings.Contains(got.said, each) {
			t.Errorf("the help does not say %q: %s", each, got.said)
		}
	}
}

// TestCatalogueReachesEachWord checks that each word reaches its work:
// what each says is what the word said as a verb of its own.
func TestCatalogueReachesEachWord(t *testing.T) {
	for _, each := range []struct {
		words []string
		said  string
	}{
		{[]string{"list", "webb"}, "webb: A gold segmented primary"},
		{[]string{"resources", "can"}, `"kind":"can"`},
		{[]string{"inventory", "spitzer"}, "spitzer"},
		{[]string{"census", "jimo"}, "jimo"},
		{[]string{"hash", "--match", "^can$"}, "can\t1\t"},
		{[]string{"render", "webb", "--dry-run"},
			"1 views -> out/catalogue\n"},
		{[]string{"pdf", "--book", catalogueBook, "--dry-run"},
			"2 cards -> out/catalogue.pdf\n"},
	} {
		got := catalogueRan(each.words...)
		if got.code != nothing || !strings.Contains(got.said, each.said) {
			t.Errorf("%q gave %d, said %q, wrong %q", each.words, got.code,
				got.said, got.wrongSaid)
		}
	}
}

// TestCatalogueReachesMaturity checks that the verb reports the named
// kind and rejects a family that is missing from the catalogue.
func TestCatalogueReachesMaturity(t *testing.T) {
	selected := catalogueRan("maturity", "--family", "fire", "can")
	lines := strings.Split(strings.TrimSpace(selected.said), "\n")
	if selected.code != nothing || len(lines) != 2 {
		t.Fatalf("maturity selection gave %d, said %q, wrong %q",
			selected.code, selected.said, selected.wrongSaid)
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 2 || fields[0] != "can" || fields[1] != "fire" {
		t.Fatalf("maturity selected %q", lines[1])
	}
	got := catalogueRan("maturity", "--family", "no-such-family")
	if got.code == nothing || got.said != "" ||
		!strings.Contains(got.wrongSaid, `no family "no-such-family"`) {
		t.Errorf("maturity gave %d, said %q, wrong %q", got.code, got.said,
			got.wrongSaid)
	}
}

// TestCatalogueOutIsEachWordsOwn checks that --out is render's directory
// and pdf's file, as each took it.
func TestCatalogueOutIsEachWordsOwn(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "book")
	file := filepath.Join(t.TempDir(), "book.pdf")
	for _, each := range []struct {
		words []string
		said  string
	}{
		{[]string{"render", "webb", "--out", directory, "--dry-run"},
			"1 views -> " + directory + "\n"},
		{[]string{"pdf", "--book", catalogueBook, "--out", file,
			"--dry-run"}, "2 cards -> " + file + "\n"},
	} {
		got := catalogueRan(each.words...)
		if got.code != nothing || got.said != each.said {
			t.Errorf("%q gave %d, said %q, wrong %q", each.words, got.code,
				got.said, got.wrongSaid)
		}
	}
}

// TestCatalogueRefusesAMissingOrUnknownWord checks that no word, and a
// word catalogue does not take, are refused, saying the words.
// anti-test of TestCatalogueReachesEachWord
func TestCatalogueRefusesAMissingOrUnknownWord(t *testing.T) {
	words := "the words are list, resources, inventory, census, hash, " +
		"maturity, render, pdf"
	for _, each := range []struct {
		words []string
		said  string
	}{
		{nil, "no word given; " + words},
		{[]string{"zebra"}, "zebra is not a word of catalogue; " + words},
	} {
		got := catalogueRan(each.words...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, each.said) {
			t.Errorf("%q gave %d, said %q, wrong %q", each.words, got.code,
				got.said, got.wrongSaid)
		}
	}
}

// TestCatalogueKeepsEachWordToItsFlags checks that a flag given to a
// word that never took it is refused, naming the words that do, before
// the word runs.
// anti-test of TestCatalogueReachesEachWord
func TestCatalogueKeepsEachWordToItsFlags(t *testing.T) {
	for _, each := range []struct {
		words []string
		said  string
	}{
		{[]string{"list", "webb", "--numbers"},
			"--numbers belongs to maturity, not list"},
		{[]string{"census", "--dry-run"},
			"--dry-run belongs to render and pdf, not census"},
		{[]string{"maturity", "--out", "elsewhere"},
			"--out belongs to render and pdf, not maturity"},
		{[]string{"pdf", "--models", "elsewhere"}, "--models belongs to " +
			"list and resources and inventory and render, not pdf"},
	} {
		got := catalogueRan(each.words...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, each.said) {
			t.Errorf("%q gave %d, said %q, wrong %q", each.words, got.code,
				got.said, got.wrongSaid)
		}
	}
}

// Render, run dry, says how many views it would draw and where, and
// draws none.
func Example_catalogue() {
	got := catalogueRan("render", "webb", "--dry-run")
	fmt.Print(got.said)
	// Output:
	// 1 views -> out/catalogue
}
