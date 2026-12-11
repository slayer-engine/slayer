package sources

import (
	"os"
	"path/filepath"
	"testing"
)

// shelfSettings writes text as slayer's settings file for the test, with
// SLAYER_SHELF out of the environment.
func shelfSettings(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	t.Setenv(Placed, "")
	if err := os.Unsetenv(Placed); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestTheShelfComesFromTheFileAndTheEnvironmentOverridesIt: the shelf key
// places the shelf, and SLAYER_SHELF wins over it.
func TestTheShelfComesFromTheFileAndTheEnvironmentOverridesIt(t *testing.T) {
	shelfSettings(t, "shelf /srv/file-shelf\n")
	if got, err := Here(); err != nil || got != "/srv/file-shelf" {
		t.Fatalf("the file gave %q, %v", got, err)
	}
	t.Setenv(Placed, "/srv/env-shelf")
	if got, err := Here(); err != nil || got != "/srv/env-shelf" {
		t.Fatalf("the variable gave %q, %v", got, err)
	}
}

// anti-test: a file that does not name a shelf leaves none placed, and a
// refused file is not taken for one that names none.
func TestAFileWithNoShelfPlacesNoneAndARefusedOneDoesNotEither(t *testing.T) {
	shelfSettings(t, "incoming-days 3\n")
	if _, err := Here(); err == nil {
		t.Error("a shelf was placed with none named")
	}
	shelfSettings(t, "shelf /srv/file-shelf\nbogus-key 1\n")
	if got, err := Here(); err == nil || got != "" {
		t.Errorf("a refused file placed %q, %v", got, err)
	}
}
