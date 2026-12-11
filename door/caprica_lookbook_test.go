package door

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// lookbookManifest writes a manifest of twelve views, each with its two
// files, into a folder, and gives the manifest's path.
func lookbookManifest(t *testing.T, folder string) string {
	t.Helper()
	const views = 12
	var frames []string
	for i := 0; i < views; i++ {
		directory := filepath.Join(folder, fmt.Sprintf("view-%d", i))
		if err := os.MkdirAll(directory, folderMode); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"proof.png", "raw.exr"} {
			if err := os.WriteFile(filepath.Join(directory, name),
				[]byte("x"), fileMode); err != nil {
				t.Fatal(err)
			}
		}
		frames = append(frames, fmt.Sprintf(`{"Title": "View %d", `+
			`"Caption": "c", "Directory": "view-%d", "Image": "proof.png", `+
			`"Raw": "raw.exr"}`, i, i))
	}
	text := `{"Title": "Caprica", "Introduction": "i", "ArtDirection": "a", ` +
		`"Sources": [{"Title": "s", "URL": "https://example.org/s"}], ` +
		`"Frames": [` + strings.Join(frames, ",") + `]}`
	path := filepath.Join(folder, "lookbook.json")
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

// slayer caprica-lookbook --help shows the verb's help line and its two
// flags. Puzzlemouth keeps the verb's page for its documents and does
// not print it here, so the page is held to be the verb's own.
func TestCapricaLookbookHelpShowsTheVerb(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), "caprica-lookbook", "--help")
	if got.code != nothing {
		t.Fatalf("--help gave %d: %s", got.code, got.wrongSaid)
	}
	if !strings.HasPrefix(capricaLookbookHelp, "# caprica-lookbook\n") {
		t.Errorf("the page is not the verb's: %q", capricaLookbookHelp)
	}
	for _, each := range []string{"slayer caprica-lookbook",
		"make a local look book", "--manifest", "--out"} {
		if !strings.Contains(got.said, each) {
			t.Errorf("the help does not say %q: %s", each, got.said)
		}
	}
}

// slayer caprica-lookbook --manifest M --out P writes the page and says
// where, taking the old make verb's flags without its word.
func TestCapricaLookbookWritesThePage(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	folder := t.TempDir()
	out := filepath.Join(folder, "lookbook.html")
	got := running(Tool(env), "caprica-lookbook", "--manifest",
		lookbookManifest(t, folder), "--out", out)
	if got.code != nothing || got.said != "wrote "+out+"\n" {
		t.Fatalf("exit %d, said %q, wrong %q", got.code, got.said,
			got.wrongSaid)
	}
	page, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(page),
		`href="view-11/raw.exr"`) {
		t.Errorf("the page is wrong: %v", err)
	}
}

// A call with a missing flag or a stray word is refused by name, says
// nothing and writes nothing; the old word make is a stray word now.
// anti-test of TestCapricaLookbookWritesThePage
func TestCapricaLookbookRefusesWhatIsNotAskedRight(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	folder := t.TempDir()
	manifest := lookbookManifest(t, folder)
	out := filepath.Join(folder, "lookbook.html")
	for _, words := range [][]string{
		{"caprica-lookbook", "--manifest", manifest},
		{"caprica-lookbook", "--out", out},
		{"caprica-lookbook", "make", "--manifest", manifest, "--out", out},
	} {
		got := running(Tool(env), words...)
		if got.code == nothing || got.said != "" || !strings.Contains(
			got.wrongSaid, "needs --manifest and --out") {
			t.Errorf("%q: exit %d, said %q, wrong %q", words, got.code,
				got.said, got.wrongSaid)
		}
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a page was written")
	}
}

// Example_capricaLookbook shows the refusal of a call with no manifest,
// with --dry-run so that nothing could be written.
func Example_capricaLookbook() {
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now, Directory: "/"})
	got := running(Tool(env), "caprica-lookbook", "--dry-run")
	fmt.Println(got.code != nothing,
		strings.Contains(got.wrongSaid, "needs --manifest and --out"))
	// Output: true true
}
