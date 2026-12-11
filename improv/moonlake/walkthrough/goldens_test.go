package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
)

// TestMain finds the marker and score goldens in the assets repository,
// which SLAYER_ASSETS names, and stops the tests, saying so, where it does
// not.
func TestMain(m *testing.M) {
	root, err := configtest.AssetsRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	markerDir = filepath.Join(root, "goldens", "walk", "marker")
	scoreFile = filepath.Join(root, "goldens", "moonlake", "score.yaml")
	os.Exit(m.Run())
}
