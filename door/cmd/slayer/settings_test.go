package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig"
	"github.com/slayer-engine/slayer/door"
)

// useSettings writes text as the settings file for the test and leaves
// the named variables out of the environment.
func useSettings(t *testing.T, text string, unset ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	for _, key := range unset {
		t.Setenv(key, "restore-after-test")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestSlayerSettingsRespectEnvironment(t *testing.T) {
	useSettings(t, "shelf /configured/shelf\ncache /configured/cache\n", "SLAYER_CACHE")
	t.Setenv("SLAYER_SHELF", "/explicit/shelf")
	sources, err := resolveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got := slayerconfig.Getenv("SLAYER_SHELF"); got != "/explicit/shelf" {
		t.Fatal(got)
	}
	if got := slayerconfig.Getenv("SLAYER_CACHE"); got != "/configured/cache" {
		t.Fatal(got)
	}
	if sources["SLAYER_SHELF"] != "" || sources["SLAYER_CACHE"] != door.SourceConfig {
		t.Fatalf("sources %v", sources)
	}
}

func TestSettingsResolveDataAndSetsFromConfigAndReportOrigins(t *testing.T) {
	useSettings(t, "data /configured/data\nsets github.com/owner/sets@v1\n", "SLAYER_DATA", "SLAYER_SETS")
	sources, err := resolveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if slayerconfig.Getenv("SLAYER_DATA") != "/configured/data" ||
		slayerconfig.Getenv("SLAYER_SETS") != "github.com/owner/sets@v1" ||
		sources["SLAYER_DATA"] != door.SourceConfig || sources["SLAYER_SETS"] != door.SourceConfig {
		t.Fatalf("configuration sources: %v", sources)
	}
	if _, set := os.LookupEnv("SLAYER_DATA"); set {
		t.Fatal("the file's data was copied into the environment")
	}
}

// TestSettingsFindTheQueueForAzazel: the queue key is SLAYER_QUEUE by the
// same list azazel reads, and the door says it came from the file.
func TestSettingsFindTheQueueForAzazel(t *testing.T) {
	useSettings(t, "queue /configured/queue\n", "SLAYER_QUEUE")
	sources, err := resolveSettings()
	if err != nil || slayerconfig.Getenv("SLAYER_QUEUE") != "/configured/queue" ||
		sources["SLAYER_QUEUE"] != door.SourceConfig {
		t.Fatalf("queue %q, sources %v, %v", slayerconfig.Getenv("SLAYER_QUEUE"), sources, err)
	}
}

func TestSettingsNeverReplaceExplicitEmptyEnvironment(t *testing.T) {
	useSettings(t, "data /configured/data\nsets /configured/sets\n")
	t.Setenv("SLAYER_DATA", "/environment/data")
	t.Setenv("SLAYER_SETS", "")
	sources, err := resolveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if slayerconfig.Getenv("SLAYER_DATA") != "/environment/data" || slayerconfig.Getenv("SLAYER_SETS") != "" ||
		sources["SLAYER_DATA"] != "" || sources["SLAYER_SETS"] != "" {
		t.Fatalf("environment sources: %v", sources)
	}
}

// TestARefusedSettingsFileStopsTheCommand: a file that is refused is an
// error naming it, not an empty set of settings; a missing one is fine.
func TestARefusedSettingsFileStopsTheCommand(t *testing.T) {
	path := useSettings(t, "shelf /configured/shelf\nbogus-key 1\n", "SLAYER_SHELF")
	if _, err := resolveSettings(); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("a refused file gave %v; want an error naming %s", err, path)
	}
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "absent"))
	sources, err := resolveSettings()
	if err != nil || len(sources) != 0 {
		t.Fatalf("a missing file gave %v, %v", sources, err)
	}
}
