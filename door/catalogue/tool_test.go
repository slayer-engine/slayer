package catalogue

import (
	"context"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

// testPage stands for a word's page in the tests: the page itself is
// slayer catalogue's, in door.
const testPage = "# catalogue\n\nThe page is slayer catalogue's.\n"

// tool is the words declared as verbs, as the catalogue command declared
// them before it became slayer catalogue, so the tests drive a word by
// its arguments as they did. Its flags are each word's own.
func tool(ctx context.Context) *pzm.Tool {
	return toolDrawing(ctx, nativeDrawer{})
}

// toolDrawing is the tool with the given drawer in place of Metal.
func toolDrawing(ctx context.Context, drawing drawer) *pzm.Tool {
	made := pzm.New("catalogue", "browse what the manufactory can make",
		pzm.Build(""), pzm.Built(""), pzm.Who(""), pzm.Sessions(""))
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	models := pzm.Value("models", verb.NoShort, "directory of model books")
	made.Verb("list", verb.NoShort, "list", testPage, "Example_list",
		reads, func(call pzm.Call) error { return List(call) }, models)
	made.Verb("resources", verb.NoShort, "resources", testPage,
		"Example_resources", reads,
		func(call pzm.Call) error { return Resources(call) }, models)
	made.Verb("inventory", verb.NoShort, "inventory", testPage,
		"Example_inventory", reads,
		func(call pzm.Call) error { return Inventory(call) }, models)
	made.Verb("census", verb.NoShort, "census", testPage, "Example_census",
		reads, func(call pzm.Call) error { return Census(call) })
	declareTestHash(made, reads)
	declareTestDrawing(made, application{context: ctx, drawer: drawing})
	made.Verb("maturity", verb.NoShort, "maturity", testPage,
		"Example_maturity", reads,
		func(call pzm.Call) error { return Maturity(call) },
		pzm.Value("family", verb.NoShort, "family"),
		pzm.Switch("numbers", verb.NoShort, "numbers"))
	return made
}

// declareTestHash adds hash, with its flags, to the tests' tool.
func declareTestHash(made *pzm.Tool, reads verb.Facts) {
	made.Verb("hash", verb.NoShort, "hash", testPage, "Example_hash", reads,
		func(call pzm.Call) error { return HashKinds(call) },
		pzm.List(seedsFlag, verb.NoShort, "seeds"),
		pzm.Value(matchFlag, verb.NoShort, "match"),
		pzm.Value(skipFlag, verb.NoShort, "skip"),
		pzm.Switch(booksFlag, verb.NoShort, "books"))
}

// declareTestDrawing adds render and pdf, with their flags, to the
// tests' tool, drawing with the application given.
func declareTestDrawing(made *pzm.Tool, app application) {
	draws := verb.NewFacts(verb.WritesTo("a new catalogue directory"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.FullGPU)
	made.Verb("render", verb.NoShort, "render", testPage, "Example_render",
		draws, func(call pzm.Call) error { return app.render(call) },
		pzm.Value("renderer", verb.NoShort, "renderer"),
		pzm.Value("plan", verb.NoShort, "plan"),
		pzm.Value("models", verb.NoShort, "models"),
		pzm.Value("out", verb.NoShort, "out"))
	made.Verb("pdf", verb.NoShort, "pdf", testPage, "Example_pdf", draws,
		func(call pzm.Call) error { return app.pdf(call) },
		pzm.Value("book", verb.NoShort, "book"),
		pzm.Value("out", verb.NoShort, "out"),
		pzm.Switch("with-failures", verb.NoShort, "with-failures"))
}
