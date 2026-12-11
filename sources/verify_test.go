package sources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/numbers"
)

// sheet is the one paper verify's tests read: a text source, so no page
// of it needs poppler.
const sheet = "the candle burns down 6.84 millimetres an hour"

// wrongSheet is a copy of the sheet that is not the one pinned.
const wrongSheet = "the candle burns down 9.99 millimetres an hour"

// treeFile is the sheet's name in a shelf: its key, and the ending its
// url has.
const treeFile = "candle.txt"

// openFile is the mode the list is written with: the owner writes and
// anyone reads.
const openFile = 0o644

// verifyRig is what a verify test stands on: a server sending the
// sheet, a list that pins it, a shelf in a fresh folder, and research
// data quoting the sheet.
type verifyRig struct {
	dir   string
	list  string
	shelf Shelf
	data  numbers.Numbers
}

// rigged is a rig whose data quotes the sheet's text as quoted and holds
// value for it. The server and the folder go when the test does.
func rigged(t *testing.T, quoted, value string) verifyRig {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(
		answer http.ResponseWriter, _ *http.Request) {
		answer.Write([]byte(sheet))
	}))
	t.Cleanup(server.Close)
	dir := t.TempDir()
	sum := sha256.Sum256([]byte(sheet))
	list := filepath.Join(dir, "sources.yaml")
	text := "sources:\n  - key: candle\n    from: " + server.URL +
		"/candle.txt\n    licence: public domain\n    sha256: " +
		hex.EncodeToString(sum[:]) + "\n"
	if err := os.WriteFile(list, []byte(text), openFile); err != nil {
		t.Fatal(err)
	}
	data, err := numbers.Read("research.yml", []byte("numbers:\n"+
		"  - name: burn\n    value: "+value+"\n"+
		"    says: how fast the candle burns down\n    kind: measured\n"+
		"    source:\n      key: candle\n      where: its one line\n"+
		"      text: \""+quoted+"\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	return verifyRig{dir: dir, list: list, data: data,
		shelf: NewShelf(filepath.Join(dir, "shelf"), server.Client())}
}

// fetched fetches every source of the rig's list onto its shelf.
func (rig verifyRig) fetched(t *testing.T) List {
	t.Helper()
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range list.Sources() {
		if _, err := rig.shelf.Fetch(context.Background(), source,
			noonOfTheTests()); err != nil {
			t.Fatal(err)
		}
	}
	return list
}

// verdict is what Verify says of the rig's number, quoted and holding
// value, its source fetched first or not: nothing when it holds.
func verdict(t *testing.T, quoted, value string, fetch bool) string {
	t.Helper()
	rig := rigged(t, quoted, value)
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	if fetch {
		list = rig.fetched(t)
	}
	if err := Verify(list, rig.shelf, rig.data); err != nil {
		return err.Error()
	}
	return ""
}

// Verify holds each measured number to its source: on the shelf as
// pinned, its text there, and saying the number. A number that holds is
// not spoken of.
func TestVerifyIsQuietOnlyWhenEveryNumberHolds(t *testing.T) {
	if said := verdict(t, "6.84", "6.84", true); said != "" {
		t.Errorf("a number that holds was spoken of: %q", said)
	}
	// anti-test: one that does not hold is spoken of
	if said := verdict(t, "6.84", "6.8", true); !strings.Contains(said,
		"burn") {
		t.Errorf("a number that does not hold was not spoken of: %q", said)
	}
}

// anti-test of TestVerifyIsQuietOnlyWhenEveryNumberHolds
func TestANumberNotOnItsPageFails(t *testing.T) {
	said := verdict(t, "7.84", "7.84", true)
	if !strings.Contains(said, `"7.84" is not in candle`) {
		t.Errorf("text not on the page: %s", said)
	}
}

// anti-test of TestVerifyIsQuietOnlyWhenEveryNumberHolds
func TestANumberItsTextDoesNotSayFails(t *testing.T) {
	said := verdict(t, "6.84", "6.8", true)
	if !strings.Contains(said, "the page says 6.84, the data holds 6.8") {
		t.Errorf("a value the text does not say: %s", said)
	}
}

// anti-test of TestVerifyIsQuietOnlyWhenEveryNumberHolds
func TestANumberWhoseSourceIsNotOnTheShelfFails(t *testing.T) {
	said := verdict(t, "6.84", "6.84", false)
	if !strings.Contains(said, "not on the shelf") {
		t.Errorf("a source never fetched: %s", said)
	}
}

func TestExcerptLocatesTheNumberWithinItsActualContext(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	list := rig.fetched(t)
	row := citationNumber(t, "burn", "candle", 0, "6.84")
	if err := verified(list, rig.shelf, row); err != nil {
		t.Fatal(err)
	}
	// The same numeric value occurs on the page, but this quoted context
	// does not. Finding it elsewhere must not validate the claim.
	row = citationNumber(t, "burn", "candle", 0, "needles are 6.84 cm long")
	if err := verified(list, rig.shelf, row); err == nil {
		t.Fatal("accepted a nonexistent source excerpt")
	}
	row = citationNumber(t, "burn", "candle", 0, "candle")
	if err := verified(list, rig.shelf, row); err == nil {
		t.Fatal("accepted a numeric value outside the quoted excerpt")
	}
}

func TestVerificationRejectsWrongNumericTextAndUnreadablePinnedPDF(
	t *testing.T) {
	for _, pdf := range []bool{false, true} {
		rig := rigged(t, "candle", "6.84")
		if pdf {
			raw, err := os.ReadFile(rig.list)
			if err != nil {
				t.Fatal(err)
			}
			changed := strings.Replace(string(raw), "/candle.txt",
				"/candle.pdf", 1)
			if err := os.WriteFile(rig.list, []byte(changed),
				0o600); err != nil {
				t.Fatal(err)
			}
		}
		list := rig.fetched(t)
		want := "the page says candle"
		if pdf {
			want = "pdftotext could not read page"
		}
		if err := Verify(list, rig.shelf, rig.data); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Fatalf("verification boundary: %v", err)
		}
	}
}

func TestWithdrawnSourcesCannotValidateNumbers(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	if err := os.WriteFile(rig.list, []byte("sources:\n  - key: candle\n"+
		"    never: withdrawn\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	if err := verified(list, rig.shelf, rig.data[0]); err == nil ||
		!strings.Contains(err.Error(), "candle is not a source on the shelf") {
		t.Fatalf("withdrawn source: %v", err)
	}
}

func TestVerifyRefusesMissingSourceRoles(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []numbers.Number{
		citationNumber(t, "missing", "", 0, ""),
		citationNumber(t, "unknown", "absent", 0, ""),
	} {
		if err := verified(list, rig.shelf, row); err == nil ||
			!strings.Contains(err.Error(), row.Name()) {
			t.Fatalf("unverifiable row: %v", err)
		}
	}
	if got := whereIn(*citationNumber(t, "burn", "paper", 24, "").From()); got != "on page 24 of paper" {
		t.Fatal(got)
	}
}

func TestPageReaderReportsMissingTextAndUnusablePDF(t *testing.T) {
	for _, extension := range []string{".txt", ".pdf"} {
		path := filepath.Join(t.TempDir(), "absent"+extension)
		if _, err := pageOf(path, 1); err == nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("missing page: %v", err)
		}
	}
	// Poppler is the real boundary. A text file with a PDF suffix must
	// fail there, rather than passing because a value occurs in its bytes.
	path := filepath.Join(t.TempDir(), "broken.pdf")
	if err := os.WriteFile(path, []byte("a number, but not a PDF: 6.84"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := pageOf(path, 1); err == nil || !strings.Contains(err.Error(), "pdftotext") {
		t.Fatalf("bad PDF: %v", err)
	}
}

// TestPageReaderAsksPopplerForOnePage puts a stand-in pdftotext first on
// the path, and checks that pageOf asks it for the one page, in layout
// mode, and returns what it printed.
func TestPageReaderAsksPopplerForOnePage(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\necho \"args: $*\"\n"
	if err := os.WriteFile(filepath.Join(bin, "pdftotext"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	path := filepath.Join(t.TempDir(), "paper.pdf")
	got, err := pageOf(path, 24)
	if err != nil {
		t.Fatal(err)
	}
	want := "args: -layout -f 24 -l 24 " + path + " -\n"
	if got != want {
		t.Errorf("pageOf = %q, want %q", got, want)
	}
}

// shelved writes bytes into a folder as the candle source, making the
// folder if it is not there.
func shelved(t *testing.T, dir, bytes string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, treeFile), []byte(bytes),
		openFile); err != nil {
		t.Fatal(err)
	}
}

// verifiedAlone is a Verify of the rig's number with its shelf where
// ShelfFor puts it: what it said, nothing when the number holds.
func verifiedAlone(t *testing.T, rig verifyRig) string {
	t.Helper()
	dir, err := ShelfFor(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(list, NewShelf(dir, nil), rig.data); err != nil {
		return err.Error()
	}
	return ""
}

// With no shelf named, verify passes against a full shelf in the tree.
func TestVerifyPassesWithNoShelfNamed(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	shelved(t, filepath.Join(rig.dir, treeFolder), sheet)
	t.Setenv(Placed, "")
	if said := verifiedAlone(t, rig); said != "" {
		t.Fatalf("verify with no shelf named said: %s", said)
	}
}

// With no shelf named and a tree that lacks a source, verify refuses
// and names the file the tree should hold.
// anti-test of TestVerifyPassesWithNoShelfNamed
func TestVerifyRefusesATreeLackingASource(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	t.Setenv(Placed, "")
	want := filepath.Join(rig.dir, treeFolder, treeFile)
	if said := verifiedAlone(t, rig); !strings.Contains(said, want) {
		t.Fatalf("want a refusal naming %s: %s", want, said)
	}
}

// A shelf named in the environment is the one verify reads: a wrong
// copy in the tree does not rescue it, and a right copy there is not
// used.
func TestVerifyReadsTheShelfNamedNotTheTree(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	named := filepath.Join(rig.dir, "named")
	t.Setenv(Placed, named)
	shelved(t, filepath.Join(rig.dir, treeFolder), sheet)
	shelved(t, named, wrongSheet)
	if said := verifiedAlone(t, rig); !strings.Contains(said,
		"the list pins") {
		t.Fatalf("verify did not read the named shelf: %s", said)
	}
	shelved(t, filepath.Join(rig.dir, treeFolder), wrongSheet)
	shelved(t, named, sheet)
	if said := verifiedAlone(t, rig); said != "" {
		t.Fatalf("a wrong copy in the tree failed it: %s", said)
	}
}

// A shelf named by a relative path is refused, not read as the tree.
func TestShelfForRefusesARelativeName(t *testing.T) {
	t.Setenv(Placed, "elsewhere")
	if dir, err := ShelfFor("sources.yaml"); err == nil {
		t.Fatalf("a relative shelf was taken as %q", dir)
	}
}

// Choose takes the keys it is given, or every source when it is given
// none.
func TestChooseTakesTheKeysGivenOrEverySource(t *testing.T) {
	_, list, _ := papers(t, "alpha", "beta")
	one, err := list.Choose([]string{"beta"})
	if err != nil || len(one) != 1 || one[0].Key() != "beta" {
		t.Fatalf("one key: %v %v", one, err)
	}
	every, err := list.Choose(nil)
	if err != nil || len(every) != 2 {
		t.Fatalf("no key: %v %v", every, err)
	}
}

// anti-test of TestChooseTakesTheKeysGivenOrEverySource
func TestChooseRefusesAKeyNotInTheList(t *testing.T) {
	_, list, _ := papers(t, "alpha")
	picked, err := list.Choose([]string{"alpha", "nothing"})
	if err == nil || picked != nil ||
		!strings.Contains(err.Error(), "nothing is not in the list") {
		t.Fatalf("an unknown key gave %v, %v", picked, err)
	}
}

// Citations gives each source cited once, though two numbers cite it.
func TestCitationsGiveEachCitedSourceOnce(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	another := citationNumber(t, "another-claim", "candle", 0, "")
	picked, err := Citations(list, append(rig.data, another))
	if err != nil || len(picked) != 1 || picked[0].Key() != "candle" {
		t.Fatalf("citations: %v %v", picked, err)
	}
}

// anti-test of TestCitationsGiveEachCitedSourceOnce
func TestCitationsRefuseANumberCitingNothingKnown(t *testing.T) {
	rig := rigged(t, "6.84", "6.84")
	list, err := Read(rig.list)
	if err != nil {
		t.Fatal(err)
	}
	picked, err := Citations(list, numbers.Numbers{citationNumber(t, "lost claim", "unknown", 0, "")})
	if err == nil || picked != nil ||
		!strings.Contains(err.Error(), "unknown is not a source") {
		t.Fatalf("an unknown citation gave %v, %v", picked, err)
	}
}

func citationNumber(t *testing.T, name, key string, page int, excerpt string) numbers.Number {
	t.Helper()
	raw := fmt.Sprintf("numbers:\n  - name: %q\n    value: 6.84\n    says: fixture\n", name)
	if key == "" {
		raw += "    kind: picked\n    by: test fixture\n"
	} else {
		raw += fmt.Sprintf("    kind: measured\n    source:\n      key: %q\n      where: first line\n      text: \"6.84\"\n", key)
		if page != 0 {
			raw += fmt.Sprintf("      page: %d\n", page)
		}
		if excerpt != "" {
			raw += fmt.Sprintf("      excerpt: %q\n", excerpt)
		}
	}
	book, err := numbers.Read("citation.yaml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return book[0]
}
