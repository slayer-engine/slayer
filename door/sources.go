package door

// sources fetches the published work slayer cites onto this machine and
// checks it against the hashes in sources.yaml. The bytes are kept
// outside any repository, on a shelf in the scratch of whoever runs it;
// the list in the repository is the claim they are held to.
//
// Its first word says what to do: fetch, check, path or verify. Run it
// where sources.yaml is, at slayer's root. The work is in the sources
// package; this file reads the call and says the page.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/scrith/research"
	"github.com/slayer-engine/slayer/sources"
)

// sourcesPatience is how long one source may take to come: a dem of an
// island is gigabytes.
const sourcesPatience = 30 * time.Minute

// researchFlag names the switch that fetches the citations verify
// reads.
const researchFlag = "research"

// sourcesWords are the words sources takes first, in the order its page
// gives them.
var sourcesWords = []string{"fetch", "check", "path", "verify"}

// sourcesHelp is sources' page.
const sourcesHelp = `# sources

slayer sources WORD says what to do with the published work slayer
cites. Run it where sources.yaml is. The words are fetch, check, path
and verify. A missing or unknown word is refused, and the words are
said.

SLAYER_SHELF names the citation shelf, the papers numbers are verified
against. When it is set it wins. When it is unset the shelf is the
shelf folder beside sources.yaml. fetch requires a named shelf to keep
large downloads outside the tree.

## fetch [--research | KEY ...]

fetches every source in sources.yaml onto this machine, or the ones
named after it. with --research it fetches the citations that verify
reads. put the assets checkout's models/built/observatories/prima/prima.txt
excerpt on your configured shelf, as prima-ipac-observatory, before
fetching research citations.

a pinned source already here is kept. bytes that do not match their pin
are refused and removed. a source with no pin yet is kept, and its
sha256 said, to be pinned in the list by hand.

it reaches outside the machine, to where each source is published.
--research belongs to fetch and no other word.

## check

holds every pinned source on this machine to the sha256 the list pins,
and says each one: as pinned, missing, or changed. a source with no pin
is said to be so. it reaches nothing outside and writes nothing.

## path KEY

says where a source's bytes are on this machine, by its key, so fermat
and a person can open the page a number came from.

## verify

holds every measured number in slayer's research data to its source:
the source pinned in the list and on the shelf at its pin, the text the
data quotes on the page it names, and the value the data holds the one
that text says. a number that fails any of them fails the verb, and the
build that runs it first. it prints nothing when every number holds,
and one line for each that does not.

a paged source, a pdf, is read a page at a time by poppler's pdftotext;
it reaches nothing outside and writes nothing.

use fetch --research to fetch the citations that verify reads.

this is a text-and-value check. it does not infer units, range endpoints,
coefficient roles or powers from prose. those claims need source review
and the model's independent checks.`

// sourcing is where the sources verb works: its list, its shelf, its
// clock and the research data it holds to the list. unnamed is the
// refusal fetch gives when the environment names no shelf, and setup is
// the refusal of a shelf that is named and not usable.
type sourcing struct {
	list     string
	shelf    sources.Shelf
	unnamed  error
	setup    error
	now      func() time.Time
	research func() (numbers.Numbers, error)
}

// declareSources adds sources to the tool.
func declareSources(made verbDeclarations, env Env) {
	declareSourcesAt(made, sourcesAt(env))
}

// declareSourcesAt adds sources to the tool, working where it is given.
func declareSourcesAt(made verbDeclarations, at sourcing) {
	// fetch adds files to the shelf from the network. check hashes every
	// file on the shelf. path and verify only read. All are declared
	// light: only draw is declared to hold a core, and so paced.
	facts := verb.NewFacts(verb.WritesTo("the sources shelf, with fetch"),
		verb.LeavesAlone, verb.Outside, verb.NoOne, verb.Light)
	made.Verb("sources", verb.NoShort, "fetch and check the published "+
		"work slayer cites", sourcesHelp, "Example_sources", facts, at.run,
		pzm.Switch(researchFlag, verb.NoShort,
			"with fetch, fetch the citations that verify reads"))
}

// sourcesAt is where sources works for an env: the list in its working
// directory, and the shelf SLAYER_SHELF names or the one beside the list.
func sourcesAt(env Env) sourcing {
	list := filepath.Join(env.directory, sourcesList)
	dir, setup := sources.ShelfFor(list)
	_, unnamed := sources.Here()
	client := &http.Client{Timeout: sourcesPatience}
	return sourcing{list: list, shelf: sources.NewShelf(dir, client),
		unnamed: unnamed, setup: setup, now: env.now,
		research: research.Read}
}

// run does the word the call begins with.
func (at sourcing) run(call pzm.Call) error {
	args := call.Args()
	if len(args) == nothing || !isSourcesWord(args[nothing]) {
		return sourcesRefusal(args)
	}
	word, keys := args[nothing], args[one:]
	if call.On(researchFlag) && word != "fetch" {
		return errors.New("sources: --research belongs to fetch, not " + word)
	}
	if at.setup != nil {
		return at.setup
	}
	switch word {
	case "fetch":
		return at.fetch(call, keys)
	case "check":
		return at.check(call)
	case "path":
		return at.path(call, keys)
	}
	return at.verify()
}

// isSourcesWord is whether a word is one sources takes.
func isSourcesWord(word string) bool {
	for _, known := range sourcesWords {
		if word == known {
			return true
		}
	}
	return false
}

// sourcesRefusal is the refusal of a call with no word, or one sources
// does not take, saying the words it does.
func sourcesRefusal(args []string) error {
	words := strings.Join(sourcesWords, ", ")
	if len(args) == nothing {
		return fmt.Errorf("sources: no word given; the words are %s", words)
	}
	return fmt.Errorf("sources: %s is not a word of sources; the words "+
		"are %s", args[nothing], words)
}

// fetch fetches the listed sources, or those named. With --dry-run it
// says what it would fetch and fetches nothing. It refuses when no shelf
// is named, as the list holds large data that must stay out of the tree.
func (at sourcing) fetch(call pzm.Call, keys []string) error {
	if at.unnamed != nil {
		return at.unnamed
	}
	list, err := sources.Read(at.list)
	if err != nil {
		return err
	}
	chosen, err := at.fetchSources(list, call, keys)
	if err != nil {
		return err
	}
	if call.DryRun() {
		return wouldFetch(call, chosen)
	}
	if columns, live := sources.TerminalColumns(call.Out()); live {
		ctx, stop := signal.NotifyContext(context.Background(),
			os.Interrupt)
		defer stop()
		return at.shelf.FetchLive(ctx, call.Out(), columns, chosen, at.now)
	}
	return at.shelf.FetchLines(call.Out(), chosen, at.now)
}

// wouldFetch says each source a dry run would fetch, and from where.
func wouldFetch(call pzm.Call, chosen []sources.Source) error {
	for _, source := range chosen {
		if _, err := fmt.Fprintf(call.Out(), "%s: would fetch %s\n",
			source.Key(), source.From()); err != nil {
			return err
		}
	}
	return nil
}

// fetchSources selects named sources, or just the citations behind the
// published numbers when requested.
func (at sourcing) fetchSources(list sources.List, call pzm.Call,
	keys []string) ([]sources.Source, error) {
	if !call.On(researchFlag) {
		return list.Choose(keys)
	}
	if len(keys) != nothing {
		return nil, errors.New("sources: use --research without " +
			"explicit source keys")
	}
	data, err := at.research()
	if err != nil {
		return nil, err
	}
	return sources.Citations(list, data)
}

// check holds every source to its pin.
func (at sourcing) check(call pzm.Call) error {
	list, err := sources.Read(at.list)
	if err != nil {
		return err
	}
	var failed []error
	for _, source := range list.Sources() {
		said, err := at.shelf.Check(source)
		if err != nil {
			failed = append(failed, err)
			continue
		}
		if _, err := fmt.Fprintln(call.Out(), said); err != nil {
			return errors.Join(append(failed, err)...)
		}
	}
	return errors.Join(failed...)
}

// path says where one source's bytes are.
func (at sourcing) path(call pzm.Call, keys []string) error {
	if len(keys) != one {
		return errors.New("sources: name one source by its key")
	}
	list, err := sources.Read(at.list)
	if err != nil {
		return err
	}
	source, found := list.Find(keys[nothing])
	if !found {
		return fmt.Errorf("sources: %s is not in the list", keys[nothing])
	}
	_, err = fmt.Fprintln(call.Out(), at.shelf.Path(source))
	return err
}

// verify holds every measured number to its source. It says nothing of a
// number that holds, and why of each that does not, so a build that runs
// it first shows a line only when there is something to mend.
func (at sourcing) verify() error {
	list, err := sources.Read(at.list)
	if err != nil {
		return err
	}
	data, err := at.research()
	if err != nil {
		return err
	}
	return sources.Verify(list, at.shelf, data)
}
