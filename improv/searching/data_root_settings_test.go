package searching

import (
	"os"
	"path/filepath"
	"testing"
)

// dataSettings writes text as slayer's settings file for the test, with
// SLAYER_DATA out of the environment.
func dataSettings(t *testing.T, text string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	t.Setenv(dataRootSetting, "")
	if err := os.Unsetenv(dataRootSetting); err != nil {
		t.Fatal(err)
	}
}

// TestTheDataRootComesFromTheFileAndTheEnvironmentOverridesIt: the data
// key roots a relative path, and SLAYER_DATA wins over it.
func TestTheDataRootComesFromTheFileAndTheEnvironmentOverridesIt(t *testing.T) {
	dataSettings(t, "data /srv/file-data\n")
	if got, err := dataPath("a.csv"); err != nil || got != "/srv/file-data/a.csv" {
		t.Fatalf("the file gave %q, %v", got, err)
	}
	t.Setenv(dataRootSetting, "/srv/env-data")
	if got, err := dataPath("a.csv"); err != nil || got != "/srv/env-data/a.csv" {
		t.Fatalf("the variable gave %q, %v", got, err)
	}
}

// anti-test: a file that names no data folder refuses a relative path.
func TestAFileWithNoDataRootRefusesARelativePath(t *testing.T) {
	dataSettings(t, "incoming-days 3\n")
	if _, err := dataPath("a.csv"); err == nil {
		t.Error("a relative path was rooted with no data folder named")
	}
}
