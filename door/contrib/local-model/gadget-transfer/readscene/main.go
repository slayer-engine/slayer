// Command readscene checks a gadget pilot set with Slayer's reader and reports
// the runtime placement fields the pilot verifies.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/slayer/set"
)

type placement struct {
	Recipe string  `json:"recipe"`
	East   float64 `json:"east"`
	North  float64 `json:"north"`
}

// run reads a scene's origin and text as JSON from standard input, has
// slayer's set reader read the scene, and writes each gadget exhibit's
// recipe and east and north position as JSON to standard output.
func run() error {
	var input struct {
		Origin string `json:"origin"`
		Scene  string `json:"scene"`
	}
	decoder := json.NewDecoder(os.Stdin)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return err
	}
	if !filepath.IsAbs(input.Origin) {
		return fmt.Errorf("scene origin must be absolute")
	}
	scene, err := set.Read(input.Origin, []byte(input.Scene))
	if err != nil {
		return err
	}
	things := make(map[string]placement)
	for _, thing := range scene.Things() {
		recipe, found := scene.Recipe(thing.Recipe())
		if !found || recipe.Kind() != manufacture.GadgetAssemblyKind {
			return fmt.Errorf("exhibit %q has no resolved gadget assembly", thing.Name())
		}
		east, north := thing.At()
		things[thing.Name()] = placement{Recipe: thing.Recipe(), East: east, North: north}
	}
	if len(things) == 0 {
		return fmt.Errorf("scene must have at least one gadget exhibit")
	}
	return json.NewEncoder(os.Stdout).Encode(things)
}

// main runs run and exits with status 1, the error on standard error,
// when it fails.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
