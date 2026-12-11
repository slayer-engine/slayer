package door

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/janearc/puzzlemouth/pzm"
	"github.com/slayer-engine/slayer/interfaces/terminal/mocks"
	"github.com/slayer-engine/slayer/sources"
	"go.uber.org/mock/gomock"
)

// sourcesSheet is the one paper the sources tests serve: a text source,
// so no page of it needs poppler.
const sourcesSheet = "the candle burns down 6.84 millimetres an hour"

// sourcesOpen is the mode the list is written with: the owner writes
// and anyone reads.
const sourcesOpen = 0o644

// sourcesClaims is research data already read, handed to a sourcing.
type sourcesClaims numbers.Numbers

// read is the data, as a sourcing asks for it.
func (data sourcesClaims) read() (numbers.Numbers, error) {
	return numbers.Numbers(data), nil
}

// sourcesRig is what a sources test stands on: a server sending the
// sheet and a folder, taken away when it is done.
type sourcesRig struct {
	server *httptest.Server
	dir    string
}

// done takes the rig away.
func (made sourcesRig) done() {
	made.server.Close()
	os.RemoveAll(made.dir)
}

// sheetSum is the sha256 of the sheet, as the list pins it.
func sheetSum() string {
	sum := sha256.Sum256([]byte(sourcesSheet))
	return hex.EncodeToString(sum[:])
}

// sourcesStanding is a sourcing on a rig: the sheet served and listed as
// candle with the pin given (none when it is empty), a shelf in a fresh
// folder, and research data quoting the sheet's text as quoted and
// holding value for it.
func sourcesStanding(pin, quoted, value string) (sourcing, sourcesRig) {
	made := sourcesRig{server: httptest.NewServer(http.HandlerFunc(func(
		answer http.ResponseWriter, _ *http.Request) {
		answer.Write([]byte(sourcesSheet))
	}))}
	made.dir, _ = os.MkdirTemp("", "sources-verb")
	text := "sources:\n  - key: candle\n    from: " + made.server.URL +
		"/candle.txt\n    licence: public domain\n"
	if pin != "" {
		text += "    sha256: " + pin + "\n"
	}
	list := filepath.Join(made.dir, "sources.yaml")
	os.WriteFile(list, []byte(text), sourcesOpen)
	data, _ := numbers.Read("research.yml", []byte("numbers:\n"+
		"  - name: burn\n    value: "+value+"\n"+
		"    says: how fast the candle burns down\n    kind: measured\n"+
		"    source:\n      key: candle\n      where: its one line\n"+
		"      text: \""+quoted+"\"\n"))
	return sourcing{list: list, now: noon,
		shelf: sources.NewShelf(filepath.Join(made.dir, "shelf"),
			made.server.Client()),
		research: sourcesClaims(data).read}, made
}

// sourcesTool is a tool with only sources on it, working where the
// sourcing says.
func sourcesTool(at sourcing) *pzm.Tool {
	made := pzm.New("slayer", "sources", pzm.Build(""), pzm.Built(""),
		pzm.Who(""), pzm.Sessions(""))
	declareSourcesAt(made, at)
	return made
}

// sourcesRan runs the words on the sourcing and says the exit and all
// that was said.
func sourcesRan(at sourcing, args ...string) (int, string) {
	got := running(sourcesTool(at), append([]string{"sources"}, args...)...)
	return got.code, got.said + got.wrongSaid
}

// Fetch with --dry-run says what it would bring onto the shelf, and the
// shelf stays empty.
func Example_sources() {
	at, made := sourcesStanding("", "6.84", "6.84")
	defer made.done()
	code, said := sourcesRan(at, "fetch", "--dry-run")
	said, _, _ = strings.Cut(said, "http")
	list, _ := sources.Read(at.list)
	candle, _ := list.Find("candle")
	_, err := os.Stat(at.shelf.Path(candle))
	fmt.Println(code, said, os.IsNotExist(err))
	// Output: 0 candle: would fetch  true
}

// Check holds a pinned source to its hash; one not yet fetched is said
// to be missing, and the word fails.
func Example_sourcesCheck() {
	at, made := sourcesStanding(strings.Repeat("a", 64), "6.84", "6.84")
	defer made.done()
	code, said := sourcesRan(at, "check")
	fmt.Println(code, strings.Contains(said, "not on the shelf"))
	// Output: 1 true
}

// Path says where a source's bytes are, under the shelf, by its key.
func Example_sourcesPath() {
	at, made := sourcesStanding("", "6.84", "6.84")
	defer made.done()
	_, said := sourcesRan(at, "path", "candle")
	fmt.Println(filepath.Base(strings.TrimSpace(said)))
	// Output: candle.txt
}

// Verify holds each measured number to its source: on the shelf as
// pinned, its text there, and saying the number. A number that holds is
// not spoken of: verify prints nothing and leaves nought.
func Example_sourcesVerify() {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	sourcesRan(at, "fetch")
	code, said := sourcesRan(at, "verify")
	fmt.Print(said)
	fmt.Println(code)
	// Output:
	// 0
}

// sources --help says what it is and its one flag, and the tool's help
// lists it.
func TestSourcesHelpShowsThePage(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), "sources", "--help")
	if got.code != nothing || !strings.Contains(got.said,
		"fetch and check the published work slayer cites") ||
		!strings.Contains(got.said, "--research") {
		t.Fatalf("%d: %s%s", got.code, got.said, got.wrongSaid)
	}
	if listed := running(Tool(env), "--help").said; !strings.Contains(
		listed, "sources") {
		t.Fatalf("the tool's help does not list sources: %s", listed)
	}
}

// each word is reached through the real tool, working in the folder the
// env gives, on the shelf SLAYER_SHELF names.
func TestSourcesWordsAreReachedThroughTheTool(t *testing.T) {
	_, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	t.Setenv(sources.Placed, filepath.Join(made.dir, "shelf"))
	env := envIn(t, context.Background(), made.dir)
	for word, want := range map[string]string{
		"fetch --dry-run": "candle: would fetch",
		"check":           "not on the shelf",
		"path candle":     "candle.txt",
	} {
		got := running(Tool(env), append([]string{"sources"},
			strings.Fields(word)...)...)
		if !strings.Contains(got.said+got.wrongSaid, want) {
			t.Errorf("%s said %q, want %q", word, got.said+got.wrongSaid,
				want)
		}
	}
	// the real research data cites sources this list does not hold
	if got := running(Tool(env), "sources", "verify"); got.code == nothing {
		t.Errorf("verify held research data to a list that lacks its "+
			"sources: %s", got.said)
	}
}

// a call with no word, or one that is not a word of sources, is refused
// and the words are said.
// anti-test of TestSourcesWordsAreReachedThroughTheTool
func TestSourcesRefusesAMissingOrUnknownWordAndSaysTheWords(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	for _, args := range [][]string{{"sources"}, {"sources", "frobnicate"}} {
		got := running(Tool(env), args...)
		if got.code == nothing || !strings.Contains(got.said+got.wrongSaid,
			"the words are fetch, check, path, verify") {
			t.Errorf("%v: %d %s%s", args, got.code, got.said, got.wrongSaid)
		}
	}
}

// --research is fetch's, and no other word's.
// anti-test of TestResearchFetchGetsEachCitedSourceOnce
func TestResearchBelongsToFetch(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	for _, word := range []string{"check", "path", "verify"} {
		code, said := sourcesRan(at, word, "--research")
		if code != 1 || !strings.Contains(said, "--research belongs to fetch") {
			t.Errorf("%s --research gave %d: %s", word, code, said)
		}
	}
}

// A shelf named by a relative path is refused by every word, naming the
// variable.
// anti-test of TestSourcesWordsAreReachedThroughTheTool
func TestSourcesRefuseARelativeShelf(t *testing.T) {
	t.Setenv(sources.Placed, "elsewhere")
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), "sources", "check")
	if got.code != 1 || !strings.Contains(got.wrongSaid, sources.Placed) {
		t.Fatalf("%d: %s%s", got.code, got.said, got.wrongSaid)
	}
}

// Fetch brings an unpinned source onto the shelf and says its hash, to
// be pinned in the list.
func TestFetchBringsAnUnpinnedSourceAndSaysItsHash(t *testing.T) {
	at, made := sourcesStanding("", "6.84", "6.84")
	defer made.done()
	_, said := sourcesRan(at, "fetch")
	want := fmt.Sprintf("candle: fetched, not pinned: sha256 %s, %d bytes\n",
		sheetSum(), len(sourcesSheet))
	if said != want {
		t.Errorf("fetch said %q, want %q", said, want)
	}
}

// Fetch refuses with no shelf named, and says how to name one.
func TestFetchRefusesWithNoShelfNamed(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	at.unnamed = errors.New("no shelf; set SLAYER_SHELF")
	code, said := sourcesRan(at, "fetch")
	if code != 1 || !strings.Contains(said, "SLAYER_SHELF") {
		t.Errorf("fetch with no shelf gave %d: %s", code, said)
	}
}

// fetch takes the keys it is given, refuses one not in the list, and
// path wants exactly one.
func TestTheWordsTakeKeys(t *testing.T) {
	at, made := sourcesStanding("", "6.84", "6.84")
	defer made.done()
	if code, said := sourcesRan(at, "fetch", "nothing"); code != 1 ||
		!strings.Contains(said, "not in the list") {
		t.Errorf("fetch of an unknown key gave %d: %s", code, said)
	}
	if code, said := sourcesRan(at, "path"); code != 1 {
		t.Errorf("path of nothing gave %d: %s", code, said)
	}
	if code, said := sourcesRan(at, "path", "missing"); code != 1 ||
		!strings.Contains(said, "not in the list") {
		t.Errorf("unknown path: %d %s", code, said)
	}
}

// every word names the catalogue it could not read.
func TestSourceWordsIdentifyMissingCatalogues(t *testing.T) {
	at, made := sourcesStanding("", "6.84", "6.84")
	defer made.done()
	at.list = filepath.Join(t.TempDir(), "absent.yaml")
	for _, word := range sourcesWords {
		args := []string{word}
		if word == "path" {
			args = append(args, "candle")
		}
		if code, said := sourcesRan(at, args...); code != 1 ||
			!strings.Contains(said, "absent.yaml") {
			t.Fatalf("%s with missing catalogue: %d %s", word, code, said)
		}
	}
}

// failedSourceOutput models a closed pipe at the verb's output boundary.
func failedSourceOutput(t *testing.T, err error) *mocks.MockWriter {
	writer := mocks.NewMockWriter(gomock.NewController(t))
	writer.EXPECT().Write(gomock.Any()).Return(0, err).AnyTimes()
	return writer
}

func TestSourceWordsPropagateOutputFailures(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	if code, said := sourcesRan(at, "fetch"); code != 0 {
		t.Fatal(said)
	}
	// verify is not among them: it writes nothing when every number
	// holds, as this rig's does, so it has no output to fail.
	for _, args := range [][]string{{"fetch", "--dry-run"}, {"fetch"},
		{"check"}, {"path", "candle"}} {
		var wrong bytes.Buffer
		want := errors.New("the source output pipe closed")
		code := sourcesTool(at).Run(append([]string{"sources"}, args...),
			failedSourceOutput(t, want), &wrong)
		if code != 1 || !strings.Contains(wrong.String(), want.Error()) {
			t.Fatalf("%v: %d %s", args, code, wrong.String())
		}
	}
}

func TestSourceFetchIdentifiesANetworkRefusal(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	made.server.Close()
	code, said := sourcesRan(at, "fetch")
	if code != 1 || !strings.Contains(said, "Get \""+made.server.URL) ||
		!strings.Contains(said, "connection refused") {
		t.Fatalf("network failure: %d %s", code, said)
	}
}

// verify refuses research data it cannot read, and says why.
// anti-test of Example_sourcesVerify
func TestVerifyRefusesUnreadableResearch(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	defer made.done()
	want := errors.New("research was unreadable")
	at.research = func() (numbers.Numbers, error) { return nil, want }
	if code, said := sourcesRan(at, "verify"); code != 1 ||
		!strings.Contains(said, want.Error()) {
		t.Fatalf("research failure: %d %s", code, said)
	}
}

// verify fails a number its source does not hold, and says which.
// anti-test of Example_sourcesVerify
func TestVerifyFailsANumberItsSourceDoesNotSay(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.8")
	defer made.done()
	sourcesRan(at, "fetch")
	code, said := sourcesRan(at, "verify")
	if code != 1 || !strings.Contains(said, "burn") {
		t.Errorf("a number that does not hold left %d and said %q", code,
			said)
	}
}

func TestResearchFetchGetsEachCitedSourceOnce(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	t.Cleanup(made.done)
	data, err := os.ReadFile(at.list)
	if err != nil {
		t.Fatal(err)
	}
	unused := "  - key: unused\n    from: " + made.server.URL +
		"/unused.txt\n    licence: public domain\n"
	if err := os.WriteFile(at.list, append(data, unused...),
		sourcesOpen); err != nil {
		t.Fatal(err)
	}
	claims, err := at.research()
	if err != nil {
		t.Fatal(err)
	}
	another, err := numbers.Read("another.yaml", []byte("numbers:\n"+
		"  - name: another-claim\n    value: 6.84\n    says: second claim\n"+
		"    kind: measured\n    source:\n      key: candle\n      where: first line\n      text: \"6.84\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	at.research = sourcesClaims(append(claims, another[0])).read

	code, said := sourcesRan(at, "fetch", "--research")
	if code != 0 || strings.Count(said, "candle:") != 1 ||
		strings.Contains(said, "unused") {
		t.Fatalf("research fetch gave %d: %s", code, said)
	}
	if code, said := sourcesRan(at, "verify"); code != 0 {
		t.Fatalf("verify after research fetch gave %d: %s", code, said)
	}
}

// anti-test of TestResearchFetchGetsEachCitedSourceOnce
func TestResearchFetchRefusesExplicitKeys(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	t.Cleanup(made.done)
	code, said := sourcesRan(at, "fetch", "--research", "candle")
	if code != 1 || !strings.Contains(said, "explicit source keys") {
		t.Fatalf("research fetch with a key gave %d: %s", code, said)
	}
}

// anti-test of TestResearchFetchGetsEachCitedSourceOnce
func TestResearchFetchRefusesUnknownCitation(t *testing.T) {
	at, made := sourcesStanding(sheetSum(), "6.84", "6.84")
	t.Cleanup(made.done)
	data, err := numbers.Read("missing.yaml", []byte("numbers:\n"+
		"  - name: missing claim\n    value: 1\n    says: missing fixture\n"+
		"    kind: measured\n    source:\n      key: unknown\n      where: first line\n      text: \"1\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	at.research = sourcesClaims(data).read
	code, said := sourcesRan(at, "fetch", "--research")
	if code != 1 || !strings.Contains(said, "unknown is not a source") {
		t.Fatalf("research fetch of an unknown citation gave %d: %s",
			code, said)
	}
}
