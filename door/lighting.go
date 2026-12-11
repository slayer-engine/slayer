package door

// lighting-census prints a saved lighting census as JSON, by the census
// package's Summarize. It draws nothing and writes nothing; the census
// itself is made by the draw-tagged test in census/.

import (
	"encoding/json"
	"errors"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/census"
)

// lightingRootFlag names the folder a saved census is read from.
const lightingRootFlag = "root"

// lightingReferenceFlag names the mode every other mode is compared to.
const lightingReferenceFlag = "reference"

// lightingDefaultReference is the reference when none is given.
const lightingDefaultReference = "cpu"

// lightingHelp is lighting-census's page.
const lightingHelp = `# lighting-census

Print a saved lighting census as JSON: each case's modes compared with
the reference mode, read from the saved linear frames. Nothing is drawn.
--root is the census's output folder. --reference is cpu, the default,
or gpu-native-meshes; an approximate mode is refused as a reference.
`

// declareLightingCensus adds the lighting-census verb to the tool.
func declareLightingCensus(made verbDeclarations) {
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("lighting-census", verb.NoShort,
		"print a saved lighting census as JSON", lightingHelp,
		"Example_lightingCensus", reads, lightingCensus,
		pzm.Value(lightingRootFlag, verb.NoShort,
			"census output directory"),
		pzm.Value(lightingReferenceFlag, verb.NoShort,
			"cpu (default) or gpu-native-meshes"))
}

// lightingCensus prints the census saved under the root given.
func lightingCensus(call pzm.Call) error {
	root := call.Value(lightingRootFlag)
	if root == "" || len(call.Args()) != 0 {
		return errors.New("lighting-census needs --root DIRECTORY " +
			"and no positional arguments")
	}
	reference := call.Value(lightingReferenceFlag)
	if reference == "" {
		reference = lightingDefaultReference
	}
	report, err := census.Summarize(root, reference)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(call.Out())
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
