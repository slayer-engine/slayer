package authoring_test

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/vaults/authoring"
	"gopkg.in/yaml.v3"
)

// rebuildVariable, set to 1, writes the Caprica companions from the
// tracked sources before they are held to the packed bytes.
const rebuildVariable = "SLAYER_REBUILD_CAPRICA_YAZ"

// Both Caprica companions are packed from the tracked sources as slayer
// vaults pack packs a folder, and the tracked archives are those bytes.
// The inline companion carries the populated set, its four Hatzegopteryx
// pose profiles and the city provenance file (sardine profiles now come from
// manufactory's registry), and each reads back as its source.
func TestCapricaFixturesArePacked(t *testing.T) {
	const example = "testdata/caprica-binary"
	repo := filepath.Join("..", "..")
	source, err := os.Open(filepath.Join(repo, example, "vaults-authoring.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	doc, err := authoring.DecodeYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	external := t.TempDir()
	writeDocument(t, external, doc)
	checkPackedFixture(t, external, filepath.Join(repo, example, "vaults-authoring.yaz"))

	folder := t.TempDir()
	copied := make(map[authoring.AssetPath][]byte)
	add := func(key authoring.AssetPath) []byte {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(string(key))))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, folder, key, content)
		copied[key] = content
		return content
	}
	doc.Scene = authoring.AssetPath(path.Join(example, string(doc.Scene)))
	scene := add(doc.Scene)
	var contents struct {
		Scene struct {
			Recipes map[string]struct {
				Animal struct{ File string }
			}
			World struct{ Spots map[string]yaml.Node }
		}
	}
	if err := yaml.Unmarshal(scene, &contents); err != nil {
		t.Fatal(err)
	}
	for _, recipe := range contents.Scene.Recipes {
		ref := recipe.Animal.File
		if ref == "" {
			continue
		}
		key, err := authoring.ResolveAsset(doc.Scene, ref)
		if err != nil {
			t.Fatal(err)
		}
		add(key)
	}
	for key, entity := range doc.Entities {
		if entity.Asset != "" {
			entity.Asset = authoring.AssetPath(path.Join(example, string(entity.Asset)))
			doc.Entities[key] = entity
			add(entity.Asset)
		}
	}
	if len(copied) != 6 {
		t.Fatalf("expected the scene, four profiles and one provenance asset, got %d files", len(copied))
	}
	for _, name := range []string{"azure-flock-art-key", "azure-flock-art-fill", "azure-flock-art-rim"} {
		record := doc.Entities[name]
		if _, ok := contents.Scene.World.Spots[record.Selector]; !ok || record.Parent != "flock" || record.Kind != "light" {
			t.Errorf("flock light %q does not match a scene spot: %+v", name, record)
		}
	}
	if deps := doc.Cameras["local-city"].Dependencies; len(deps) != 1 || deps[0] != "caprica-city-pad" {
		t.Errorf("unexpected city camera dependencies: %v", deps)
	}
	writeDocument(t, folder, doc)
	decoded := checkPackedFixture(t, folder, filepath.Join(repo, example, "vaults-authoring-inline.yaz"))
	if len(decoded.Files) != len(copied) {
		t.Fatalf("the inline companion lists %d files, not %d", len(decoded.Files), len(copied))
	}
	for key, want := range copied {
		if got := readAsset(t, decoded, key); !bytes.Equal(got, want) {
			t.Errorf("bundled file %q differs from source bytes", key)
		}
	}
}

// checkPackedFixture packs folder and holds the archive at name to those
// bytes, writing it first when the rebuild variable says so, and is the
// archive decoded.
func checkPackedFixture(t *testing.T, folder, name string) authoring.Document {
	t.Helper()
	encoded := packFolder(t, folder)
	if os.Getenv(rebuildVariable) == "1" {
		if err := os.WriteFile(name, encoded, 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(want, encoded) {
		t.Fatalf("fixture %s is not the folder packed; %s=1 rebuilds it",
			name, rebuildVariable)
	}
	decoded, err := authoring.DecodeYAZ(reading(want))
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

// packFolder is the folder packed: gathered, then encoded from the folder.
func packFolder(t *testing.T, folder string) []byte {
	t.Helper()
	root, err := os.OpenRoot(folder)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	return packed(t, root.FS())
}

// writeDocument writes doc into folder as its yaz.yaml.
func writeDocument(t *testing.T, folder string, doc authoring.Document) {
	t.Helper()
	var encoded bytes.Buffer
	if err := authoring.EncodeYAML(&encoded, doc); err != nil {
		t.Fatal(err)
	}
	writeFile(t, folder, authoring.DocumentName, encoded.Bytes())
}

// writeFile writes content at a virtual path beneath folder.
func writeFile(t *testing.T, folder string, key authoring.AssetPath, content []byte) {
	t.Helper()
	name := filepath.Join(folder, filepath.FromSlash(string(key)))
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, content, 0644); err != nil {
		t.Fatal(err)
	}
}

// readAsset is a bundled file's bytes, read through the document.
func readAsset(t *testing.T, doc authoring.Document, key authoring.AssetPath) []byte {
	t.Helper()
	file, err := doc.OpenAsset(key, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	got, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestPathResolutionAndFilesValidation(t *testing.T) {
	base := authoring.AssetPath("scenes/caprica/main.yaml")
	got, err := authoring.ResolveAsset(base, "../../profiles/fish.yaml")
	if err != nil || got != "profiles/fish.yaml" {
		t.Fatalf("resolved path %q, error %v", got, err)
	}
	for _, ref := range []string{"../../../outside.yaml", "/outside.yaml", "x//file.yaml", "https://example.org/asset", "x\\file.yaml"} {
		if result, err := authoring.ResolveAsset(base, ref); err == nil {
			t.Errorf("resolved invalid reference %q to %q", ref, result)
		}
	}

	doc, err := authoring.DecodeYAML(strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	good := authoring.BundledFile{SHA256: digestOf(bundleScene)}
	for name, files := range map[string]map[authoring.AssetPath]authoring.BundledFile{
		"empty list":      {},
		"missing scene":   {"other.yaml": good},
		"outside key":     {doc.Scene: good, "../outside.yaml": good},
		"file tree clash": {doc.Scene: good, "folder": good, "folder/inside.yaml": good},
		"document listed": {doc.Scene: good, authoring.DocumentName: good},
		"upper-case hex":  {doc.Scene: {SHA256: strings.ToUpper(good.SHA256)}},
		"short digest":    {doc.Scene: {SHA256: good.SHA256[:10]}},
	} {
		t.Run(name, func(t *testing.T) {
			doc.Files = files
			if err := doc.Validate(); err == nil {
				t.Fatal("accepted an invalid files list")
			}
		})
	}
}

// A document that lists files reads them from its archive alone: one
// read as YAML, with no archive, never falls back to the disk, and an
// explicit empty list is refused. One that lists none reads the disk.
func TestListedFilesNeverReadTheDisk(t *testing.T) {
	if _, err := authoring.DecodeYAML(strings.NewReader(valid + "files: {}\n")); err == nil {
		t.Fatal("decoded a document with an explicit empty files list")
	}
	doc, err := authoring.DecodeYAML(strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, string(doc.Scene)), []byte("external scene"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	file, err := doc.OpenAsset(doc.Scene, root)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	doc.Files = map[authoring.AssetPath]authoring.BundledFile{
		doc.Scene: {SHA256: digestOf("external scene")}}
	if file, err = doc.OpenAsset(doc.Scene, root); err == nil {
		file.Close()
		t.Fatal("a document that lists files read one from the disk")
	}
	if err := authoring.EncodeYAZ(io.Discard, doc, nil); err == nil {
		t.Fatal("encoded listed files with no source to read them from")
	}
}
