package door

// caprica-lookbook lays out twelve completed local renders from a JSON
// manifest as one HTML page, by capricalookbook. It reads the manifest
// and the files it names and writes the page named; it renders and
// publishes nothing.

import (
	"errors"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/capricalookbook"
)

// capricaLookbookHelp is caprica-lookbook's page.
const capricaLookbookHelp = `# caprica-lookbook

slayer caprica-lookbook --manifest MANIFEST.json --out PAGE.html

Read a JSON manifest of twelve completed image and raw pairs; write an
HTML page with relative links.

The manifest has Title, Introduction, ArtDirection, a nonempty Sources
list of Title and an HTTPS URL, and exactly twelve Frames, each with
Title, Caption, Directory, Image and Raw. Directory may be absolute or
relative to the manifest; Image and Raw are paths inside it. A missing
file or an incomplete caption is refused. The page is written to --out,
which is not the manifest. This renders nothing and publishes nothing.
`

// declareCapricaLookbook adds the caprica-lookbook verb to the tool.
func declareCapricaLookbook(made verbDeclarations) {
	facts := verb.NewFacts(verb.WritesTo("the specified HTML page"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("caprica-lookbook", verb.NoShort, "make a local look book",
		capricaLookbookHelp, "Example_capricaLookbook", facts,
		capricaLookbookMade,
		pzm.Value("manifest", verb.NoShort, "JSON manifest with twelve views"),
		pzm.Value("out", verb.NoShort, "HTML page to write"))
}

// capricaLookbookMade checks the call and writes the page of its
// manifest.
func capricaLookbookMade(call pzm.Call) error {
	if len(call.Args()) != nothing || !call.Given("manifest") ||
		!call.Given("out") {
		return errors.New("needs --manifest and --out")
	}
	return capricalookbook.Make(capricalookbook.Request{
		Manifest: call.Value("manifest"), Out: call.Value("out"),
		DryRun: call.DryRun()}, call.Out())
}
