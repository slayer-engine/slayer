package door

// catalogue browses what the manufactory can make: it lists the
// specimens, measures them, compares researched missions with the
// factory, hashes what each kind makes, prints the maturity table, and
// renders a specimen book and composes it into a PDF.
//
// Its first word says which. Each word takes the flags it took when it
// was a verb of the catalogue command, and no other. The work is in the
// catalogue package; this file reads the call and says the page.

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/catalogue"
)

// The flags of catalogue's words, as they were named when each word was
// a verb of its own. dry-run is pzm's, given to render and pdf.
const (
	catalogueModelsFlag   = "models"
	catalogueRendererFlag = "renderer"
	cataloguePlanFlag     = "plan"
	catalogueOutFlag      = "out"
	catalogueBookFlag     = "book"
	catalogueFailuresFlag = "with-failures"
	catalogueSeedsFlag    = "seeds"
	catalogueMatchFlag    = "match"
	catalogueSkipFlag     = "skip"
	catalogueBooksFlag    = "books"
	catalogueFamilyFlag   = "family"
	catalogueNumbersFlag  = "numbers"
	catalogueDryRunFlag   = "dry-run"
)

// catalogueWords are the words catalogue takes first, in the order its
// page gives them.
var catalogueWords = []string{"list", "resources", "inventory", "census",
	"hash", "maturity", "render", "pdf"}

// catalogueFlags are the flags each word takes. --out is render's
// directory and pdf's file, as it was.
var catalogueFlags = map[string][]string{
	"list":      {catalogueModelsFlag},
	"resources": {catalogueModelsFlag},
	"inventory": {catalogueModelsFlag},
	"census":    nil,
	"hash": {catalogueSeedsFlag, catalogueMatchFlag, catalogueSkipFlag,
		catalogueBooksFlag},
	"maturity": {catalogueFamilyFlag, catalogueNumbersFlag},
	"render": {catalogueRendererFlag, cataloguePlanFlag,
		catalogueModelsFlag, catalogueOutFlag, catalogueDryRunFlag},
	"pdf": {catalogueBookFlag, catalogueOutFlag, catalogueFailuresFlag,
		catalogueDryRunFlag},
}

// catalogueHelp is catalogue's page: the pages of the old verbs, one
// section to a word.
const catalogueHelp = `# catalogue

slayer catalogue WORD browses what the manufactory can make. The words
are list, resources, inventory, census, hash, maturity, render and pdf.
A missing or unknown word is refused, and the words are said. Each word
takes its own flags and no other's; --out is render's directory and
pdf's file.

## list [KIND ...] [--models DIR]

Names, descriptions and supported detail levels.

## resources [KIND ...] [--models DIR]

JSON lines for each advertised detail, seed 1, without drawing.
Counts shared geometry once and reports construction allocations
separately. These are not native or whole-process working-set
estimates. Failed rows remain visible.

## inventory [KIND ...] [--models DIR]

JSON inventory at quick detail, seed 1. Optional kind names select
models. Part counts preserve panels and instances; maturity review
remains explicit.

## census [MISSION ...]

JSON report from a cited, explicitly incomplete mission survey.
Optional mission kind names select rows. Unlaunched concepts remain
eligible.

## hash [--seeds N,...] [--match RE] [--skip RE] [--books]

slayer catalogue hash prints one line per kind and seed: the kind, the
seed, how many things it makes, and a SHA-256 of every field of every
material and shape it makes, and of every placement at time zero. Two
runs that print the same line made the same object in all of that, byte
for byte.

--seeds takes numbers split on commas and is 1 when not given. --match
keeps the kinds whose name matches a pattern, and --skip leaves out the
kinds that match one. A kind that cannot be made prints its refusal in
place of the hash, so a refusal that changes shows as a changed line.

--books prints every species of every animal and plant book instead, at
each seed, one line per option set. --skip does not apply to books.
A function, channel or unsafe pointer in what is made cannot be read: it
is written as there or not, and its type is reported on standard error,
so that a hash which cannot see inside one says so.

## maturity [KIND ...] [--family NAME] [--numbers]

The manufactory's object maturity report: for each kind, how much
geometry it is made of, the details it can be made at, and how many of
the numbers it reads are measured and how many picked. With no KIND
every kind is listed; with some, only those. --family keeps the kinds of
one family, as the family column names it. --numbers lists, under each
kind, the names of the numbers it reads.

The report counts; it does not judge. A kind with many parts and no
measured number is a detailed guess. See
doc/model/spacecraft/object-maturity.md.

## render [KIND ...] [--plan FILE] [--renderer gpu|cpu] [--out DIR]

Render all named kinds, or the names following render. A plan supplies
detail levels, camera, lighting and image budgets. The default is a
small quick-detail book. Native Metal rendering is the default. To trace
explicitly on the processor, give --renderer cpu; there is no automatic
fallback. Open the destination's index.html to browse. --models names a
directory of model books, with no embedded fallback. --out is a new
directory, or a book to resume; the default is out/catalogue.

A specimen that fails is marked failed on its card with the reason, and
the run goes on to the next. At the end the run names every specimen
that failed and exits non-zero.

If the destination is not there, a new book is made. If it holds a book
(a catalogue.json this command wrote), a second run resumes it: cards
already rendered under the same plan are kept and not redrawn; failed
and pending cards are drawn; kinds added to the menu are added and
drawn; kinds the menu no longer has are dropped from the index and
named. A card drawn under a different plan is drawn again. Each card
keeps the record of the binary that drew it. If the destination exists
and is not a book, the run refuses it and changes nothing.

## pdf [--book DIR] [--out FILE] [--with-failures]

Compose a finished specimen book into one PDF, to send to someone who
has not got the book. It holds a cover, with the date the book was
drawn, the counts and the binary that drew it; a contents page with
each specimen's page number; then one page for each specimen, in the
menu's order. A specimen's page has its picture across the page, its
group and kind, the description, the recipe and source notes, the
references as links, and where the picture came from: the settings
hash, the binary and the device. Notes too long for one page run on to
the next. The reader's sidebar lists the groups and kinds.

--book is the rendered book, out/catalogue when not given, and --out
the new PDF file, out/catalogue.pdf when not given. The book is what
render wrote, and the date is when its record was last written. A book
holding pending or failed cards is refused, with the cards named;
render it to completion first, or give --with-failures to compose it
anyway, with a page for each card that did not render, saying why. A
character the PDF's fonts lack is refused, naming it and the card. The
destination must be new.`

// cataloguing is where the catalogue verb works: the context a render
// or a pdf stops on.
type cataloguing struct {
	ctx context.Context
}

// wordCall is the verb's call handed to a word, the word taken off its
// arguments.
type wordCall struct {
	pzm.Call
	args []string
}

// Args are the arguments after the word.
func (call wordCall) Args() []string { return call.args }

// declareCatalogue adds catalogue to the tool.
func declareCatalogue(made verbDeclarations, env Env) {
	declareCatalogueAt(made, cataloguing{ctx: env.ctx})
}

// declareCatalogueAt adds catalogue to the tool, working on the context
// given.
func declareCatalogueAt(made verbDeclarations, at cataloguing) {
	// render writes a book, as pdf writes one file; the other words read.
	// All are declared light: only draw is declared to hold a core.
	//ninja:vow blade each command says its own facts beside its verbs
	facts := verb.NewFacts(verb.WritesTo("a new catalogue directory or "+
		"a book to resume with render, and a new PDF file with pdf"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("catalogue", verb.NoShort, "browse what the manufactory "+
		"can make", catalogueHelp, "Example_catalogue", facts, at.run,
		catalogueFlagDeclarations()...)
}

// catalogueFlagDeclarations are the flags of every word, each declared
// once; the help says which word takes it.
func catalogueFlagDeclarations() []pzm.Flag {
	return []pzm.Flag{
		pzm.Value(catalogueModelsFlag, verb.NoShort, "list, resources, "+
			"inventory, render: directory of model books"),
		pzm.Value(catalogueRendererFlag, verb.NoShort,
			"render: native GPU (default) or cpu"),
		pzm.Value(cataloguePlanFlag, verb.NoShort,
			"render: checked YAML or JSON render plan"),
		pzm.Value(catalogueOutFlag, verb.NoShort, "render: new directory "+
			"or book to resume; pdf: new PDF file"),
		pzm.Value(catalogueBookFlag, verb.NoShort,
			"pdf: rendered book directory; default out/catalogue"),
		pzm.Switch(catalogueFailuresFlag, verb.NoShort,
			"pdf: give each card that did not render a page saying why"),
		pzm.List(catalogueSeedsFlag, verb.NoShort,
			"hash: seeds to make each kind from, default 1"),
		pzm.Value(catalogueMatchFlag, verb.NoShort,
			"hash: only kinds matching this pattern"),
		pzm.Value(catalogueSkipFlag, verb.NoShort,
			"hash: leave out kinds matching this pattern"),
		pzm.Switch(catalogueBooksFlag, verb.NoShort,
			"hash: the animal and plant books instead"),
		pzm.Value(catalogueFamilyFlag, verb.NoShort,
			"maturity: keep only the kinds of this family"),
		pzm.Switch(catalogueNumbersFlag, verb.NoShort,
			"maturity: list the numbers each kind reads"),
	}
}

// run does the word the call begins with, with the arguments after it.
func (at cataloguing) run(call pzm.Call) error {
	args := call.Args()
	if len(args) == nothing || at.words()[args[nothing]] == nil {
		return catalogueRefusal(args)
	}
	word := args[nothing]
	if err := catalogueFlagRefusal(call, word); err != nil {
		return err
	}
	return at.words()[word](wordCall{Call: call, args: args[one:]})
}

// words are what each word does, by the catalogue package.
func (at cataloguing) words() map[string]func(catalogue.Call) error {
	return map[string]func(catalogue.Call) error{
		"list":      catalogue.List,
		"resources": catalogue.Resources,
		"inventory": catalogue.Inventory,
		"census":    catalogue.Census,
		"hash":      catalogue.HashKinds,
		"maturity":  catalogue.Maturity,
		"render": func(call catalogue.Call) error {
			return catalogue.Render(at.ctx, call)
		},
		"pdf": func(call catalogue.Call) error {
			return catalogue.PDF(at.ctx, call)
		},
	}
}

// catalogueRefusal is the refusal of a call with no word, or one
// catalogue does not take, saying the words it does.
func catalogueRefusal(args []string) error {
	words := strings.Join(catalogueWords, ", ")
	if len(args) == nothing {
		return fmt.Errorf("no word given; the words are %s", words)
	}
	return fmt.Errorf("%s is not a word of catalogue; the words are %s",
		args[nothing], words)
}

// catalogueFlagRefusal is the refusal of a flag given to a word that
// does not take it, naming the words that do; nil when every flag given
// is the word's own.
func catalogueFlagRefusal(call pzm.Call, word string) error {
	for _, name := range catalogueFlagNames() {
		if !call.Given(name) || slices.Contains(catalogueFlags[word], name) {
			continue
		}
		return fmt.Errorf("--%s belongs to %s, not %s", name,
			strings.Join(catalogueFlagOwners(name), " and "), word)
	}
	return nil
}

// catalogueFlagNames are the names of every word's flags, each once, in
// the order of the words.
func catalogueFlagNames() []string {
	var names []string
	for _, word := range catalogueWords {
		for _, name := range catalogueFlags[word] {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// catalogueFlagOwners are the words that take a flag, in page order.
func catalogueFlagOwners(name string) []string {
	var owners []string
	for _, word := range catalogueWords {
		if slices.Contains(catalogueFlags[word], name) {
			owners = append(owners, word)
		}
	}
	return owners
}
