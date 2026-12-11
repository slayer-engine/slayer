package door

// dispatch-check runs the model dispatcher over cases and says, for each,
// the features, the score and the tier. It calls no model, and writes
// nothing: the dispatcher has no log here.

import (
	"fmt"
	"io"
	"os"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/scrith/slayerconfig"
	"github.com/slayer-engine/slayer/door/dispatch"
)

// dispatchCheckHelp is dispatch-check's page.
const dispatchCheckHelp = `# dispatch-check

slayer dispatch-check CASES... runs the dispatcher over the cases in
each file and says, for each case, the kind of action, the counts, the
score and the tier chosen, then for each tier how many cases landed on
it. A cases file is a JSON array of cases, or one case to a line; a case
has an id and a request, and may have a previous request, a scene and an
object catalogue. A file named - is read from the standard input.

--scene FILE is the scene file for cases with no scene of their own.
--expect TIER marks each case that did not land on that tier, and exits
with an error if any did not.

The tiers are the dispatch-tier blocks of slayer's settings, or the
three the dispatcher has when there are none. No model is called.
`

// The names of dispatch-check's flags.
const (
	sceneFlag  = "scene"
	expectFlag = "expect"
	standard   = "-" // the file name that means the standard input
)

// declareDispatchCheck adds dispatch-check to the tool: it reads, and
// writes nothing.
func declareDispatchCheck(made verbDeclarations) {
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("dispatch-check", verb.NoShort, "measure the model "+
		"dispatcher over cases, with no model", dispatchCheckHelp,
		"Example_dispatchCheck", reads, dispatchCheck,
		pzm.Value(sceneFlag, verb.NoShort, "scene file for cases "+
			"without one"),
		pzm.Value(expectFlag, verb.NoShort, "the tier every case "+
			"should land on"))
}

// dispatchCheck reads what the check is made of and runs it.
func dispatchCheck(call pzm.Call) error {
	if len(call.Args()) == nothing {
		return fmt.Errorf("dispatch-check takes one or more cases files")
	}
	words, err := dispatch.DefaultWords()
	if err != nil {
		return err
	}
	settings, _, err := slayerconfig.Read()
	if err != nil {
		return err
	}
	tiers, err := dispatch.TiersFrom(settings)
	if err != nil {
		return err
	}
	check := dispatch.Check{Words: words, Tiers: tiers,
		Expect: call.Value(expectFlag)}
	scene, err := sourceOf(call.Value(sceneFlag), call.In())
	if err != nil {
		return err
	}
	check.Scene = *scene
	for _, name := range call.Args() {
		source, err := sourceOf(name, call.In())
		if err != nil {
			return err
		}
		check.Cases = append(check.Cases, *source)
	}
	return check.Run(call.Out())
}

// sourceOf is the text of a file, or of the standard input for -, with
// its name. An empty name is no source.
func sourceOf(name string, input io.Reader) (*dispatch.Source, error) {
	if name == "" {
		return &dispatch.Source{}, nil
	}
	var raw []byte
	var err error
	if name == standard {
		raw, err = io.ReadAll(input)
	} else {
		raw, err = os.ReadFile(name)
	}
	if err != nil {
		return nil, err
	}
	return &dispatch.Source{Name: name, Raw: raw}, nil
}
