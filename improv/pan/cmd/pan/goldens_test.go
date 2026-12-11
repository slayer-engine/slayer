package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
)

// oneBar is the script of one bar of crypt over one dark still, a golden in
// the assets repository beside the still it names; TestMain sets it.
var oneBar string

// TestMain finds the goldens in the assets repository, which SLAYER_ASSETS
// names, and stops the tests, saying so, where it does not.
func TestMain(m *testing.M) {
	root, err := configtest.AssetsRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	oneBar = filepath.Join(root, "goldens", "pan", "one-bar.yaml")
	os.Exit(m.Run())
}
