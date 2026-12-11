package capricalookbook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// viewCount is how many views a look book holds.
const viewCount = 12

// manifestIn writes a manifest of the number of views given, each with
// its two files, into a folder, and gives the manifest's path. The
// views' directory is named relative to the manifest.
func manifestIn(t *testing.T, folder string, views int) string {
	t.Helper()
	frames := []map[string]string{}
	for i := 0; i < views; i++ {
		directory := filepath.Join(folder, "out", fmt.Sprintf("view-%d", i))
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"proof.png", "raw.exr"} {
			if err := os.WriteFile(filepath.Join(directory, name),
				[]byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		frames = append(frames, map[string]string{
			"Title": fmt.Sprintf("View %d", i), "Caption": "a caption",
			"Directory": fmt.Sprintf("out/view-%d", i),
			"Image":     "proof.png", "Raw": "raw.exr"})
	}
	raw, err := json.Marshal(map[string]any{"Title": "Caprica",
		"Introduction": "twelve views", "ArtDirection": "invented",
		"Sources": []map[string]string{{"Title": "a source",
			"URL": "https://example.org/a"}},
		"Frames": frames})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "lookbook.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A manifest of twelve views is written as a page that links each
// view's files relative to the page and says where it wrote.
func TestMakeWritesThePageWithRelativeLinks(t *testing.T) {
	folder := t.TempDir()
	manifest := manifestIn(t, folder, viewCount)
	out := filepath.Join(folder, "page", "lookbook.html")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	var said bytes.Buffer
	err := Make(Request{Manifest: manifest, Out: out}, &said)
	if err != nil {
		t.Fatal(err)
	}
	if said.String() != "wrote "+out+"\n" {
		t.Errorf("said %q, want the page's path", said.String())
	}
	page, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<title>Caprica</title>",
		`href="../out/view-0/proof.png"`, `href="../out/view-11/raw.exr"`,
		"VIEW 12"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page does not hold %q", want)
		}
	}
}

// A dry run checks the manifest and says what it would write, and writes
// nothing.
func TestMakeDryRunWritesNothing(t *testing.T) {
	folder := t.TempDir()
	manifest := manifestIn(t, folder, viewCount)
	out := filepath.Join(folder, "lookbook.html")
	var said bytes.Buffer
	err := Make(Request{Manifest: manifest, Out: out, DryRun: true}, &said)
	if err != nil || !strings.HasPrefix(said.String(), "would write") {
		t.Fatalf("dry run: %v, said %q", err, said.String())
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a dry run wrote the page")
	}
}

// Fewer than twelve views, a page over the manifest, a manifest that is
// not there and a view's missing file are each refused, and no page is
// written.
// anti-test of TestMakeWritesThePageWithRelativeLinks
func TestMakeRefusesWhatIsNotTwelveViewsOfFiles(t *testing.T) {
	folder := t.TempDir()
	manifest := manifestIn(t, folder, viewCount)
	few := manifestIn(t, t.TempDir(), viewCount-1)
	lost := manifestIn(t, t.TempDir(), viewCount)
	if err := os.Remove(filepath.Join(filepath.Dir(lost), "out", "view-3",
		"raw.exr")); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, manifest, out, want string
	}{
		{"eleven views", few, filepath.Join(folder, "a.html"),
			"exactly twelve frames"},
		{"the manifest as the page", manifest, manifest,
			"must not replace the manifest"},
		{"no manifest", filepath.Join(folder, "none.json"),
			filepath.Join(folder, "b.html"), "none.json"},
		{"a missing file", lost, filepath.Join(folder, "c.html"),
			"frame 4 raw"},
	}
	for _, c := range cases {
		err := Make(Request{Manifest: c.manifest, Out: c.out}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one containing %q", c.name, err,
				c.want)
		}
		if _, err := os.Stat(c.out); err == nil && c.out != manifest {
			t.Errorf("%s: a page was written", c.name)
		}
	}
}
