package authoring_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/slayer-engine/slayer/vaults/authoring"
)

// unpackInto unpacks an archive into a new folder and is the folder.
func unpackInto(t *testing.T, archive []byte) string {
	t.Helper()
	doc, err := authoring.DecodeYAZ(reading(archive))
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	root, err := os.OpenRoot(folder)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := authoring.Unpack(doc, root); err != nil {
		t.Fatal(err)
	}
	return folder
}

// Gather lists every regular file beside yaz.yaml and below it, each with
// its digest, and an unpacked archive packs again to the same bytes.
func TestUnpackThenPackGivesTheSameBytes(t *testing.T) {
	source := bundleSource()
	doc, _, err := authoring.Gather(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Files) != 2 ||
		doc.Files["system.yaml"].SHA256 != digestOf(bundleScene) ||
		doc.Files["profiles/fish.yaml"].SHA256 != digestOf(bundleProfile) {
		t.Fatalf("gathered %+v", doc.Files)
	}
	archive := packed(t, source)
	folder := unpackInto(t, archive)
	written, err := os.ReadFile(filepath.Join(folder, authoring.DocumentName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(written), "files:") {
		t.Fatalf("unpack wrote a files list:\n%s", written)
	}
	if again := packFolder(t, folder); !bytes.Equal(again, archive) {
		t.Fatal("the unpacked folder packed to other bytes")
	}
}

// A folder with yaz.yaml alone packs to an archive of yaz.yaml alone,
// whose document names files beside the archive.
func TestADocumentAlonePacksWithNoFiles(t *testing.T) {
	archive := packed(t, fstest.MapFS{
		authoring.DocumentName: {Data: []byte(valid)}})
	doc, err := authoring.DecodeYAZ(reading(archive))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Files != nil {
		t.Fatalf("a lone document lists %v", doc.Files)
	}
}

// the anti-test: a link in the folder, a yaz.yaml that lists files
// itself, a scene the folder does not hold, a file with a name a virtual
// path cannot take, and a folder with no yaz.yaml are refused; unpacking
// into a folder that holds anything is refused.
// anti-test of TestUnpackThenPackGivesTheSameBytes
func TestPackAndUnpackRefuseWhatTheyCannotKeep(t *testing.T) {
	listedDocument := valid + "files: {system.yaml: {sha256: " +
		digestOf(bundleScene) + "}}\n"
	for name, change := range map[string]func(fstest.MapFS){
		"link": func(source fstest.MapFS) {
			source["link.yaml"] = &fstest.MapFile{Data: []byte("system.yaml"),
				Mode: fs.ModeSymlink}
		},
		"listed files": func(source fstest.MapFS) {
			source[authoring.DocumentName] = &fstest.MapFile{Data: []byte(listedDocument)}
		},
		"no scene":    func(source fstest.MapFS) { delete(source, "system.yaml") },
		"spaced name": func(source fstest.MapFS) { source["a name.yaml"] = &fstest.MapFile{} },
		"no document": func(source fstest.MapFS) { delete(source, authoring.DocumentName) },
		"names folded by case": func(source fstest.MapFS) {
			source["A.vox"] = &fstest.MapFile{}
			source["a.vox"] = &fstest.MapFile{}
		},
		"document folded by case": func(source fstest.MapFS) {
			source["YAZ.YAML"] = &fstest.MapFile{}
		},
	} {
		t.Run(name, func(t *testing.T) {
			source := bundleSource()
			change(source)
			if _, _, err := authoring.Gather(source); err == nil {
				t.Fatal("gathered a folder it cannot pack")
			}
		})
	}
	doc, err := authoring.DecodeYAZ(reading(packed(t, bundleSource())))
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	writeFile(t, folder, "kept.txt", []byte("kept"))
	root, err := os.OpenRoot(folder)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := authoring.Unpack(doc, root); err == nil {
		t.Fatal("unpacked into a folder that holds a file")
	}
	if _, err := os.Stat(filepath.Join(folder, authoring.DocumentName)); err == nil {
		t.Fatal("the refused unpack wrote its document")
	}
}

// Gather leaves out dotfiles, dot-folders and the paths it is asked to
// leave, says each, a folder once, and lists none of them.
func TestGatherLeavesOutDotfilesAndWhatItIsAskedTo(t *testing.T) {
	source := bundleSource()
	source[".DS_Store"] = &fstest.MapFile{Data: []byte("finder")}
	source[".git/config"] = &fstest.MapFile{Data: []byte("[core]")}
	source["profiles/.hidden.yaml"] = &fstest.MapFile{Data: []byte("no")}
	source["bundle.yaz"] = &fstest.MapFile{Data: []byte("an older pack")}
	doc, skipped, err := authoring.Gather(source, "bundle.yaz")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{".DS_Store", ".git", "bundle.yaz", "profiles/.hidden.yaml"}
	if !slices.Equal(skipped, want) {
		t.Fatalf("skipped %q, not %q", skipped, want)
	}
	if len(doc.Files) != 2 {
		t.Fatalf("listed %v", doc.Files)
	}
}

// UnpackFolder writes the whole bundle into a folder that was not there,
// and the folder packs to the archive's bytes.
func TestUnpackFolderPutsTheWholeBundleInPlace(t *testing.T) {
	archive := packed(t, bundleSource())
	doc, err := authoring.DecodeYAZ(reading(archive))
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(t.TempDir(), "bundle")
	if err := authoring.UnpackFolder(doc, folder); err != nil {
		t.Fatal(err)
	}
	if again := packFolder(t, folder); !bytes.Equal(again, archive) {
		t.Fatal("the unpacked folder packed to other bytes")
	}
}

// the anti-test: an archive with a file that fails its digest unpacks to
// nothing: no folder at the target and nothing beside it.
// anti-test of TestUnpackFolderPutsTheWholeBundleInPlace
func TestUnpackFolderLeavesNothingWhenItFails(t *testing.T) {
	archive := forge(t, listing(t, map[string]string{
		"system.yaml": digestOf("another scene")}), sceneEntry())
	doc, err := authoring.DecodeYAZ(reading(archive))
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	folder := filepath.Join(parent, "bundle")
	if err := authoring.UnpackFolder(doc, folder); err == nil {
		t.Fatal("unpacked a file that fails its digest")
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatalf("a failed unpack left %v, %v", entries, err)
	}
}
