package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/slayer/internal/commandtest"
)

var coverageCommand string

// TestMain builds the real command once, with the test's coverage mode.
func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "slayer-moonrise-command-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	coverageCommand = filepath.Join(directory, "moonrise")
	if err = commandtest.Build(".", ".", coverageCommand, testing.CoverMode()); err != nil {
		os.RemoveAll(directory)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(directory)
	os.Exit(code)
}

// runCoverageCommand bounds a real invocation and retains its diagnostics.
func runCoverageCommand(t *testing.T, args ...string) ([]byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	return exec.CommandContext(ctx, coverageCommand, args...).CombinedOutput()
}

func TestRealCommandHelpOrUsagePreservesItsPublicOptions(t *testing.T) {
	out, err := runCoverageCommand(t, "-help")
	code := 0
	if err != nil {
		var stopped *exec.ExitError
		if !errors.As(err, &stopped) {
			t.Fatalf("command did not exit: %v", err)
		}
		code = stopped.ExitCode()
	}
	// The legacy run function reports flag.ErrHelp through its error exit.
	if code != 1 || !strings.Contains(string(out), "-preview") {
		t.Fatalf("exit%d: %q", code, out)
	}
}
