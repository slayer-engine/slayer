package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The statuses a finished book's cards carry name their rendering paths.
const renderedStatus = "native GPU render"
const cpuRenderedStatus = "CPU render"

// Rendered distinguishes completed pictures from pending and failed cards.
func (view card) Rendered() bool {
	return view.Status == renderedStatus || view.Status == cpuRenderedStatus
}

// bookRecord is defined by render: the file that holds a book's cards.
const bookRecord = "catalogue.json"

// pdf composes the book named by --book into the one file named by
// --out, newly.
func (app application) pdf(call Call) error {
	if err := app.context.Err(); err != nil {
		return err
	}
	root := filepath.Join("out", "catalogue")
	if call.Given("book") {
		root = call.Value("book")
	}
	loaded, err := readBook(root, call.On("with-failures"))
	if err != nil {
		return err
	}
	destination := filepath.Join("out", "catalogue.pdf")
	if call.Given("out") {
		destination = call.Value("out")
	}
	if call.DryRun() {
		_, err := fmt.Fprintf(call.Out(), "%d cards -> %s\n",
			len(loaded.Cards), destination)
		return err
	}
	return app.write(call, loaded, root, destination)
}

// write composes the book and writes the document to a new file.
func (app application) write(call Call, loaded *book, root,
	destination string) error {
	info, err := os.Stat(filepath.Join(root, bookRecord))
	if err != nil {
		return err
	}
	composed, err := compose(loaded, root, info.ModTime(),
		call.On("with-failures"))
	if err != nil {
		return err
	}
	raw, err := composed.assemble()
	if err != nil {
		return err
	}
	made, err := os.OpenFile(destination,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, artifactMode)
	if err != nil {
		return err
	}
	if _, err := made.Write(raw); err != nil {
		made.Close()
		return err
	}
	if err := made.Close(); err != nil {
		return err
	}
	_, err = fmt.Fprintln(call.Out(), destination)
	return err
}

// readBook refuses a book with no cards, and unless failures are
// allowed, a book with any card not rendered: the pdf is for sending
// someone, and a partial book is not a full catalogue.
func readBook(root string, failures bool) (*book, error) {
	raw, err := os.ReadFile(filepath.Join(root, bookRecord))
	if err != nil {
		return nil, err
	}
	var loaded book
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return nil, err
	}
	if len(loaded.Cards) == noEntries {
		return nil, fmt.Errorf("%s holds no cards", root)
	}
	var unfinished []string
	for _, card := range loaded.Cards {
		if !card.Rendered() {
			unfinished = append(unfinished, card.unfinished())
		}
	}
	if len(unfinished) > noEntries && !failures {
		return nil, fmt.Errorf("%s is not finished: %s; run catalogue"+
			" render --out %s to finish it before composing it, or give"+
			" --with-failures to compose it with a page for each card"+
			" that did not render", root, strings.Join(unfinished, "; "),
			root)
	}
	return &loaded, nil
}

// unfinished names a card that is not rendered, with its reason if it
// failed.
func (view card) unfinished() string {
	if view.Failure == "" {
		return view.Folder + " is " + view.Status
	}
	return view.Folder + " is " + view.Status + " (" + view.Failure + ")"
}
