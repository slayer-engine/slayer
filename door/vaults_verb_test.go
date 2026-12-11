package door

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// vaultsScene and vaultsInlineScene are Caprica Vaults documents in the
// tree.
const (
	vaultsScene       = "../testdata/caprica-binary/vaults-authoring.yaz"
	vaultsInlineScene = "../testdata/caprica-binary/vaults-authoring-inline.yaz"
)

func Example_vaults() {
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now, Directory: "/"})
	got := running(Tool(env), "vaults", "/c.yaz", "--camera", "transfer",
		"--store", "/v.db", "--dry-run")
	line, _, _ := strings.Cut(got.said, "\n")
	fmt.Println(line)
	// Output:
	// would inspect /c.yaz with camera transfer using /v.db
}

// slayer vaults --help shows the verb's help and its four flags.
// Puzzlemouth keeps the verb's page for its documents and does not
// print it here.
func TestVaultsHelpIsShown(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "vaults", "--help")
	for _, want := range []string{"slayer vaults [ARGS]: inspect the " +
		"Caprica Vaults catalogue prototype", "--camera", "--store", "--at",
		"--orbital-preview"} {
		if got.code != nothing || !strings.Contains(got.said, want) {
			t.Fatalf("no %q: exit %d, said %s, wrong %s", want, got.code,
				got.said, got.wrongSaid)
		}
	}
}

// the camera is queried and the result is JSON; a dry run says what it
// would do and does not make the database.
func TestVaultsQueriesAndDryRunDoesNotWrite(t *testing.T) {
	env, _ := cacheEnv(t)
	scene, err := filepath.Abs(vaultsScene)
	if err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "vault.db")
	args := []string{"vaults", scene, "--camera", "transfer", "--store", db}
	if got := running(Tool(env), append(args, "--dry-run")...); got.code !=
		nothing {
		t.Fatalf("dry run: %s", got.wrongSaid)
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatalf("dry run created database: %v", err)
	}
	got := running(Tool(env), args...)
	if got.code != nothing {
		t.Fatalf("vaults: %s", got.wrongSaid)
	}
	var result struct {
		Camera   string
		Payloads []json.RawMessage
		Deferred []string
	}
	if err := json.Unmarshal([]byte(got.said), &result); err != nil {
		t.Fatal(err)
	}
	if result.Camera != "transfer" || len(result.Payloads) == nothing ||
		len(result.Deferred) != 4 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

// the orbital preview is asked for by name: without it the later time
// is refused, and with it the dry run says so and the query answers.
func TestVaultsOrbitalPreviewIsExplicit(t *testing.T) {
	env, _ := cacheEnv(t)
	scene, err := filepath.Abs(vaultsInlineScene)
	if err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "vault.db")
	args := []string{"vaults", scene, "--camera", "underwater", "--store",
		db, "--at", "1h"}
	dry := running(Tool(env), append(args, "--orbital-preview",
		"--dry-run")...)
	if dry.code != nothing || !strings.Contains(dry.said,
		"1h0m0s in orbital preview") {
		t.Fatalf("dry run omitted the preview mode or time: %q, %q",
			dry.said, dry.wrongSaid)
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatalf("dry run created database: %v", err)
	}
	plain := running(Tool(env), args...)
	if plain.code == nothing || !strings.Contains(plain.wrongSaid,
		"fixed-epoch attachment") {
		t.Fatalf("ordinary inspection accepted the later underwater "+
			"time: %d, %s", plain.code, plain.wrongSaid)
	}
	preview := running(Tool(env), append(args, "--orbital-preview")...)
	var result struct {
		Camera         string
		OrbitalPreview bool
	}
	if err := json.Unmarshal([]byte(preview.said), &result); err != nil {
		t.Fatalf("preview: %v, %s", err, preview.wrongSaid)
	}
	if result.Camera != "caprica-underwater-epoch" || !result.OrbitalPreview {
		t.Fatalf("unexpected result: %+v", result)
	}
}

// the anti-test: a call with no document, no camera, no store, a store
// that is not absolute or a time that is not a duration is refused by
// name, and says nothing.
// anti-test of TestVaultsQueriesAndDryRunDoesNotWrite
func TestVaultsRefusesWhatIsNotAQuery(t *testing.T) {
	env, _ := cacheEnv(t)
	store := filepath.Join(t.TempDir(), "vault.db")
	for _, args := range [][]string{
		{"vaults"},
		{"vaults", vaultsScene, "--store", store},
		{"vaults", vaultsScene, "--camera", "transfer"},
		{"vaults", vaultsScene, "--camera", "transfer", "--store",
			"vault.db"},
		{"vaults", vaultsScene, "--camera", "transfer", "--store", store,
			"--at", "soon"},
	} {
		got := running(Tool(env), args...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, "vaults: ") {
			t.Errorf("%q: exit %d, said %q, wrong %q", args, got.code,
				got.said, got.wrongSaid)
		}
	}
	if _, err := os.Stat(store); !os.IsNotExist(err) {
		t.Errorf("a refusal made the database: %v", err)
	}
}
