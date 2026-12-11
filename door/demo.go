package door

// demo lists and draws slayer's numbered smokes and named scenes, with
// modest first-look settings, by the demo package. Its first word says
// what to do: list or show. list reads and writes nothing; show draws
// one smoke or named scene and writes its PNG. The work is in the demo
// package; this file reads the call and says the page.

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/demo"
	"github.com/slayer-engine/slayer/interfaces/terminal"
	"github.com/slayer-engine/slayer/scene/smoke"
)

// demoWords are the words demo takes first, in the order its page gives
// them.
var demoWords = []string{"list", "show"}

// demoFlags names the flags that belong to show, and none other.
var demoFlags = []string{"out", "width", "height", "rays", "terminal",
	"cells"}

// demoHelp is demo's page.
const demoHelp = `# demo

slayer demo WORD says what to do with slayer's smokes and named scenes.
The words are list and show. A missing or unknown word is refused, and
the words are said.

## list

lists the shipped preview scenes by name, then the smokes by number,
with the external data each one needs. it takes no arguments and no
flags, and writes nothing.

## show [FLAGS] NUMBER|NAME

draws a smoke by its number or a named scene by its name, as a first
look. PNGs go to out/demos. A named scene is built and run from slayer's
checkout, so run it from the root. house and camera use their own scene
sizes and refuse size overrides. a smoke drawn here is a preview and
carries no verdict from slayer assess --smokes.

--out DIR is the output directory, default out/demos. --width and
--height are the preview's pixels, and --rays the samples per pixel
along each axis; each is bounded by the catalogue. --terminal also
shows the picture as terminal cells, laid out by --cells, default 80x24.
--dry-run says what would be drawn and draws nothing.
`

// declareDemo adds demo to the tool. Its facts are show's, the worse of
// the two words: list reads and writes nothing, show writes its PNG.
// Both are light: only draw is declared to hold a core, and so paced.
func declareDemo(made verbDeclarations, env Env) {
	draws := verb.NewFacts(verb.WritesTo("the demo output directory, "+
		"with show"), verb.Changes, verb.ThisMachine, verb.NoOne,
		verb.Light)
	made.Verb("demo", verb.NoShort, "list and draw smokes and named "+
		"demos", demoHelp, "Example_demo", draws, demoing{ctx: env.ctx}.run,
		pzm.Value("out", verb.NoShort,
			"output directory; default out/demos"),
		pzm.Value("width", verb.NoShort, "preview width in pixels"),
		pzm.Value("height", verb.NoShort, "preview height in pixels"),
		pzm.Value("rays", verb.NoShort,
			"samples per pixel along each axis"),
		pzm.Switch("terminal", verb.NoShort,
			"also show terminal cells"),
		pzm.Value("cells", verb.NoShort,
			"terminal dimensions; default 80x24"))
}

// demoing owns the invocation lifetime used by scene subprocesses.
type demoing struct{ ctx context.Context }

// run does the word the call begins with.
func (at demoing) run(call pzm.Call) error {
	args := call.Args()
	if len(args) == nothing || !isDemoWord(args[nothing]) {
		return demoRefusal(args)
	}
	if args[nothing] == "list" {
		return demoList(call, args[one:])
	}
	return at.show(call, args[one:])
}

// isDemoWord is whether a word is one demo takes.
func isDemoWord(word string) bool {
	for _, known := range demoWords {
		if word == known {
			return true
		}
	}
	return false
}

// demoRefusal is the refusal of a call with no word, or one demo does
// not take, saying the words it does.
func demoRefusal(args []string) error {
	words := strings.Join(demoWords, ", ")
	if len(args) == nothing {
		return fmt.Errorf("no word given; the words are %s", words)
	}
	return fmt.Errorf("%s is not a word of demo; the words are %s",
		args[nothing], words)
}

// demoList shows the smokes, scenes and data they need. It takes no
// arguments and none of show's flags.
func demoList(call pzm.Call, rest []string) error {
	if len(rest) != nothing {
		return fmt.Errorf("list takes no arguments")
	}
	for _, name := range demoFlags {
		if call.Given(name) {
			return fmt.Errorf("list takes no flags; --%s belongs to "+
				"show", name)
		}
	}
	return demo.List(call.Out())
}

// readDemoPreview checks optional overrides before creating any output.
func readDemoPreview(call pzm.Call, menu *demo.Catalogue) (*demo.Preview,
	error) {
	grace := menu.Preview.ShutdownGrace * float64(time.Second)
	given := demo.Preview{Width: menu.Preview.Width,
		Height: menu.Preview.Height, Rays: menu.Preview.Rays,
		Output:       filepath.Join("out", "demos"),
		PixelAspect:  menu.Preview.PixelAspect,
		Grace:        time.Duration(grace),
		SampleBudget: menu.Preview.SampleBudget}
	for _, option := range []struct {
		name   string
		target *int
		limit  int
	}{
		{"width", &given.Width, menu.Preview.Limits.Width},
		{"height", &given.Height, menu.Preview.Limits.Height},
		{"rays", &given.Rays, menu.Preview.Limits.Rays},
	} {
		if !call.Given(option.name) {
			continue
		}
		value, err := strconv.Atoi(call.Value(option.name))
		if err != nil || value < one || value > option.limit {
			return nil, fmt.Errorf("%s must be an integer in 1..%d",
				option.name, option.limit)
		}
		*option.target = value
	}
	if err := given.CheckSamples(given.Rays); err != nil {
		return nil, err
	}
	if call.Given("out") {
		given.Output = call.Value("out")
		if given.Output == "" {
			return nil, fmt.Errorf("out needs a directory")
		}
	}
	cells := menu.Preview.Cells
	if call.Given("cells") {
		cells = call.Value("cells")
	}
	var err error
	given.Cells, err = terminal.ParseSize(cells)
	if err != nil {
		return nil, err
	}
	return &given, nil
}

// show resolves one selector before constructing or building a scene.
func (at demoing) show(call pzm.Call, rest []string) error {
	if len(rest) != one {
		return fmt.Errorf("show wants one smoke number or demo name; " +
			"use slayer demo list")
	}
	menu, catalogueErr := demo.ReadCatalogue()
	if catalogueErr != nil {
		return catalogueErr
	}
	given, err := readDemoPreview(call, menu)
	if err != nil {
		return err
	}
	showing := demo.Showing{Out: call.Out(), DryRun: call.DryRun(),
		Terminal: call.On("terminal"), Sized: call.Given("width") ||
			call.Given("height") || call.Given("rays")}
	selector := rest[nothing]
	if number, err := strconv.Atoi(selector); err == nil {
		scene, exists := smoke.Get(number)
		if !exists {
			return fmt.Errorf("no smoke %d; use slayer demo list", number)
		}
		return demo.ShowSmoke(showing, *given, scene)
	}
	for _, preset := range menu.Demos {
		if preset.Name == selector {
			return demo.ShowNamed(at.ctx, showing, *given, preset)
		}
	}
	return fmt.Errorf("no demo %q; use slayer demo list", selector)
}
