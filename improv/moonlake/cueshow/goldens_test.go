package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
)

// scoreGolden and cuesGolden are the test score and its cue sheet, goldens
// in the assets repository; TestMain sets them.
var scoreGolden, cuesGolden string

// TestMain finds the goldens in the assets repository, which SLAYER_ASSETS
// names, and stops the tests, saying so, where it does not.
func TestMain(m *testing.M) {
	root, err := configtest.AssetsRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	scoreGolden = filepath.Join(root, "goldens", "moonlake", "score.yaml")
	cuesGolden = filepath.Join(root, "goldens", "moonlake", "cues.yaml")
	os.Exit(m.Run())
}
