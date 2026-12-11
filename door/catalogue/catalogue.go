// Package catalogue lists what the manufactory can make and renders a
// local specimen book of it. Its entry points are the words of slayer
// catalogue, declared in door: each takes a Call holding the arguments
// after the word, the flags and where to write.
package catalogue

import (
	"context"
	"fmt"
	"io"
)

// noEntries is defined as an empty selection.
const noEntries = 0

// Call is what a word reads of its run: the arguments after the word,
// the flags it was given and where it writes. A puzzlemouth call is
// one, and so is the call slayer catalogue hands a word.
type Call interface {
	Args() []string
	Out() io.Writer
	Value(name string) string
	On(name string) bool
	List(name string) []string
	Given(name string) bool
	DryRun() bool
}

type application struct {
	context context.Context
	drawer  drawer
}

// Render is catalogue render on the native Metal path, stopping between
// specimens once ctx is cancelled.
func Render(ctx context.Context, call Call) error {
	return application{context: ctx, drawer: nativeDrawer{}}.render(call)
}

// PDF is catalogue pdf: a rendered book composed into one new PDF file.
func PDF(ctx context.Context, call Call) error {
	return application{context: ctx, drawer: nativeDrawer{}}.pdf(call)
}

// List reads the same checked menu that supplies the rendered book.
func List(call Call) error {
	menu, err := menuForCall(call)
	if err != nil {
		return err
	}
	entries, err := menu.selectEntries(call.Args())
	if err != nil {
		return err
	}
	for _, entry := range entries {
		_, err := fmt.Fprintf(call.Out(), "%s: %s %v\n",
			entry.Kind, entry.About, entry.Details)
		if err != nil {
			return err
		}
	}
	return nil
}
