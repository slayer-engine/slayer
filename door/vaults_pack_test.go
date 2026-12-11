package door

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/vaults/authoring"
)

// packDocument is a bundle folder's yaz.yaml: one view of the scene beside
// it, and a shot of it at the moment the when gives.
func packDocument(date string) string {
	return `version: 1
world: test-world
scene: scenes/set.yaml
cameras:
  alias: {name: only}
  spring: {name: only, scene: scenes/set.yaml, when: {date: "` + date +
		`", timeofday: 1200, utc-offset: {value: -4, unit: h}}}
`
}

// packScene is a small grounded set lit by the sun at a place, which a
// when can be written over.
const packScene = `"$schema": https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: packed
  seed: 1
  light: sun
  film: {width: 64, height: 36, rays: 1, exposure: 1}
  cameras:
    only: {title: only, orientation: {look_at: [0, 0, 2]}, location: {at: [0, -5, 2]}}
  location: {lat: 38.8853, lon: -77.0386}
`

// packFolder is a bundle folder with its document, its scene and a
// profile beside the scene, its view's when on the date given.
func packFolderOn(t *testing.T, date string) string {
	t.Helper()
	folder := t.TempDir()
	scenes := filepath.Join(folder, "scenes")
	if err := os.Mkdir(scenes, folderMode); err != nil {
		t.Fatal(err)
	}
	written(t, folder, authoring.DocumentName, packDocument(date))
	written(t, scenes, "set.yaml", packScene)
	written(t, scenes, "profile.yaml", "# the profile\n")
	return folder
}

// packFolder is a bundle folder whose when is the spring equinox.
func packFolder(t *testing.T) string {
	t.Helper()
	return packFolderOn(t, "2026-03-20")
}

// progressEnv is an env whose progress lines, standard error, go to the
// buffer given.
func progressEnv(t *testing.T, progress io.Writer) Env {
	t.Helper()
	env, err := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         noon, Directory: t.TempDir(), Progress: progress})
	if err != nil {
		t.Fatal(err)
	}
	return env
}

// pack leaves out dotfiles, a dot-folder and the archive it wrote before
// inside the folder, says each on standard error, and lists none.
func TestVaultsPackSaysWhatItLeftOut(t *testing.T) {
	var said bytes.Buffer
	env := progressEnv(t, &said)
	folder := packFolder(t)
	written(t, folder, ".DS_Store", "finder")
	if err := os.Mkdir(filepath.Join(folder, ".git"), folderMode); err != nil {
		t.Fatal(err)
	}
	written(t, filepath.Join(folder, ".git"), "config", "[core]")
	out := filepath.Join(folder, "bundle.yaz")
	for range pair {
		if got := running(Tool(env), "vaults", "pack", folder, "--out", out); got.code != nothing {
			t.Fatalf("pack: %s", got.wrongSaid)
		}
	}
	for _, want := range []string{"skipped .DS_Store", "skipped .git",
		"skipped bundle.yaz"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("pack did not say %q: %q", want, said.String())
		}
	}
	doc, file, err := authoring.OpenYAZ(out)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if len(doc.Files) != pair {
		t.Fatalf("listed %v", doc.Files)
	}
}

// the anti-test: a when the scene keys refuse never packs, a dry run
// included, and a draw of an archive over the cap is refused unread.
// anti-test of TestVaultsPackAndUnpackRoundTrip
func TestVaultsRefuseABadWhenAndAnArchiveOverTheCap(t *testing.T) {
	env, _ := cacheEnv(t)
	folder := packFolderOn(t, "banana")
	out := filepath.Join(t.TempDir(), "bundle.yaz")
	for _, dry := range []bool{true, false} {
		args := []string{"vaults", "pack", folder, "--out", out}
		if dry {
			args = append(args, "--dry-run")
		}
		got := running(Tool(env), args...)
		if got.code == nothing || !strings.Contains(got.wrongSaid, `view "spring"`) {
			t.Errorf("a banana date packed: %d, %q", got.code, got.wrongSaid)
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("a refused pack wrote the archive: %v", err)
	}
	huge := filepath.Join(t.TempDir(), "huge.yaz")
	file, err := os.Create(huge)
	if err != nil {
		t.Fatal(err)
	}
	// A sparse file: its size is over the cap, and it holds no blocks.
	if err := file.Truncate(authoring.MaxArchiveBytes + one); err != nil {
		t.Fatal(err)
	}
	file.Close()
	got := running(Tool(env), "draw", huge, "--camera", "alias", "--dry-run")
	if got.code == nothing || !strings.Contains(got.wrongSaid, "exceeds") {
		t.Fatalf("an archive over the cap was drawn: %d, %q", got.code, got.wrongSaid)
	}
}

// writeMislisted writes at path an archive that decodes and whose one
// file does not match the digest its document lists for it.
func writeMislisted(t *testing.T, path string) {
	t.Helper()
	sum := sha256.Sum256([]byte("another scene"))
	doc := authoring.Document{Version: 1, World: "test-world",
		Scene:   "scenes/set.yaml",
		Cameras: map[string]authoring.Camera{"alias": {Name: "only"}},
		Files: map[authoring.AssetPath]authoring.BundledFile{
			"scenes/set.yaml": {SHA256: hex.EncodeToString(sum[:])}}}
	var document, archive bytes.Buffer
	if err := authoring.EncodeYAML(&document, doc); err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(&archive)
	for name, data := range map[string][]byte{
		authoring.DocumentName: document.Bytes(),
		"scenes/set.yaml":      []byte(packScene)} {
		entry, err := writer.Create(name)
		if err == nil {
			_, err = entry.Write(data)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, archive.Bytes(), fileMode); err != nil {
		t.Fatal(err)
	}
}

// the anti-test: unpacking an archive whose file fails its digest leaves
// no folder at the target and nothing beside it.
// anti-test of TestVaultsPackAndUnpackRoundTrip
func TestVaultsUnpackLeavesNothingWhenItFails(t *testing.T) {
	env, _ := cacheEnv(t)
	out := filepath.Join(t.TempDir(), "bundle.yaz")
	writeMislisted(t, out)
	parent := t.TempDir()
	got := running(Tool(env), "vaults", "unpack", out, filepath.Join(parent, "bundle"))
	if got.code == nothing {
		t.Fatal("unpacked a broken file")
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != nothing {
		t.Fatalf("a failed unpack left %v, %v", entries, err)
	}
}

// vaults pack writes the folder as a .yaz that lists every file, and a
// dry run says so and writes nothing; vaults unpack writes it back, and
// the unpacked folder packs to the same bytes.
func TestVaultsPackAndUnpackRoundTrip(t *testing.T) {
	env, _ := cacheEnv(t)
	folder := packFolder(t)
	out := filepath.Join(t.TempDir(), "bundle.yaz")
	dry := running(Tool(env), "vaults", "pack", folder, "--out", out, "--dry-run")
	if dry.code != nothing || !strings.Contains(dry.said, "would pack 2 files") {
		t.Fatalf("dry run: %q, %q", dry.said, dry.wrongSaid)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("the dry run wrote the archive: %v", err)
	}
	if got := running(Tool(env), "vaults", "pack", folder, "--out", out); got.code != nothing {
		t.Fatalf("pack: %s", got.wrongSaid)
	}
	doc, file, err := authoring.OpenYAZ(out)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if len(doc.Files) != 2 || doc.Cameras["spring"].When == nil {
		t.Fatalf("packed %+v", doc)
	}
	unpacked := filepath.Join(t.TempDir(), "unpacked")
	if got := running(Tool(env), "vaults", "unpack", out, unpacked); got.code != nothing {
		t.Fatalf("unpack: %s", got.wrongSaid)
	}
	again := filepath.Join(t.TempDir(), "again.yaz")
	if got := running(Tool(env), "vaults", "pack", unpacked, "--out", again); got.code != nothing {
		t.Fatalf("pack again: %s", got.wrongSaid)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(again)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("the unpacked folder packed to other bytes")
	}
}

// the anti-test: pack with no --out, an --out that is not a .yaz, an
// inspection flag, or a folder with a link in it, and unpack into a
// folder that holds a file, are refused by name and write nothing.
// anti-test of TestVaultsPackAndUnpackRoundTrip
func TestVaultsPackRefusesWhatItCannotPack(t *testing.T) {
	env, _ := cacheEnv(t)
	folder := packFolder(t)
	linked := packFolder(t)
	if err := os.Symlink(filepath.Join(linked, "scenes", "set.yaml"),
		filepath.Join(linked, "link.yaml")); err != nil {
		t.Fatal(err)
	}
	place := t.TempDir()
	out := filepath.Join(place, "bundle.yaz")
	full := t.TempDir()
	written(t, full, "kept.txt", "kept")
	for _, args := range [][]string{
		{"vaults", "pack", folder},
		{"vaults", "pack", folder, "--out", filepath.Join(place, "bundle.zip")},
		{"vaults", "pack", folder, "--out", out, "--camera", "alias"},
		{"vaults", "pack", linked, "--out", out},
		{"vaults", "unpack", vaultsInlineScene, full},
		{"vaults", "unpack", vaultsInlineScene},
		{"vaults", vaultsScene, "--out", out},
	} {
		got := running(Tool(env), args...)
		if got.code == nothing || !strings.Contains(got.wrongSaid, "vaults") {
			t.Errorf("%q: exit %d, wrong %q", args, got.code, got.wrongSaid)
		}
	}
	if entries, err := os.ReadDir(place); err != nil || len(entries) != nothing {
		t.Errorf("a refusal wrote into the output folder: %v, %v", entries, err)
	}
	if entries, err := os.ReadDir(full); err != nil || len(entries) != one {
		t.Errorf("a refused unpack wrote into the full folder: %v, %v", entries, err)
	}
}
