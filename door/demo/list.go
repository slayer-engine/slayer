package demo

import (
	"fmt"
	"io"

	"github.com/slayer-engine/slayer/scene/smoke"
)

// List shows stable smoke numbers, scene names and external data needs.
func List(out io.Writer) error {
	menu, err := ReadCatalogue()
	if err != nil {
		return err
	}
	for _, preset := range menu.Demos {
		_, err := fmt.Fprintf(out, "%s: %s\n", preset.Name, preset.About)
		if err != nil {
			return err
		}
	}
	for _, scene := range smoke.All() {
		needs := ""
		if len(scene.Inputs) != nothing {
			needs = fmt.Sprintf(" (data: %v)", scene.Inputs)
		}
		_, err := fmt.Fprintf(out, "%d: %s%s\n",
			scene.Number, scene.Name, needs)
		if err != nil {
			return err
		}
	}
	return nil
}
