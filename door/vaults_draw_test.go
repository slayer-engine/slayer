//go:build draw

package door

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/slayer-engine/slayer/vaults/authoring"
)

func TestVaultDrawStagesTheEmbeddedSet(t *testing.T) {
	directory := t.TempDir()
	const scene = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Vault test scene
  setting: space
  light: none
  film: {width: 8, height: 6, rays: 1, wide: 35, exposure: 1}
  cameras:
    native-eye:
      location: {at: [0, -5, 0]}
      orientation: {look_at: [0, 0, 0]}
  world:
    materials:
      warm: {glow: {srgb_linear: [1, 0.25, 0.1]}, source: eye}
    boxes:
      visible: {middle: [0, 0, 0], size: [2, 1, 2], material: warm, source: eye}
`
	doc := authoring.Document{
		Version: 1, World: "test-world", Scene: "set.yaml",
		Cameras: map[string]authoring.Camera{"alias": {Name: "native-eye"}},
	}
	path := filepath.Join(directory, "scene.yaz")
	writeVaultTestDocument(t, path, doc, fstest.MapFS{
		"set.yaml": {Data: []byte(scene)}})
	// A conflicting file beside the archive is never the set source.
	written(t, directory, "set.yaml", "scene: [")
	env := envIn(t, context.Background(), directory)
	out := filepath.Join(directory, "drawn.png")
	said := drew(t, env, path, "--camera", "alias", "--renderer", "cpu", "--out", out)
	if !strings.Contains(said, `Vaults view "alias" uses set camera "native-eye"`) {
		t.Fatal(said)
	}
	picture := pictureOf(t, out)
	if picture.Bounds().Dx() != 8 || picture.Bounds().Dy() != 6 || picture.RGBAAt(4, 3).R == 0 {
		t.Fatal("expected an 8×6 still of the illuminated embedded box")
	}
	for _, each := range []struct {
		args []string
		want string
	}{
		{nil, "requires --camera"},
		{[]string{"--camera", "native-eye"}, "has no view"},
		{[]string{"--camera", "alias", "--at", "1s"}, "authored scene epoch"},
		{[]string{"--camera", "alias", "--source-path", "set.yaml"}, "does not support --source-path"},
		{[]string{"--camera", "alias", "--out", path}, "would overwrite its input archive"},
	} {
		got := running(Tool(env), append([]string{"draw", path, "--dry-run"}, each.args...)...)
		if !strings.Contains(got.wrongSaid, each.want) {
			t.Fatalf("%v: wanted %q, got %+v", each.args, each.want, got)
		}
	}
}

// writeVaultTestDocument packs doc with every file in files listed, as
// slayer vaults pack would, and writes the archive at path.
func writeVaultTestDocument(t *testing.T, path string, doc authoring.Document, files fstest.MapFS) {
	t.Helper()
	doc.Files = make(map[authoring.AssetPath]authoring.BundledFile)
	for name, file := range files {
		sum := sha256.Sum256(file.Data)
		doc.Files[authoring.AssetPath(name)] = authoring.BundledFile{
			SHA256: hex.EncodeToString(sum[:])}
	}
	var encoded bytes.Buffer
	if err := authoring.EncodeYAZ(&encoded, doc, files); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

// profileScene is an embedded set whose one plant names its profile
// file beside it, as an archive's scene names the files it reads.
const profileScene = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Vault profile scene
  setting: space
  light: none
  film: {width: 8, height: 6, rays: 1, wide: 35, exposure: 1}
  cameras:
    native-eye:
      location: {at: [0, -5, 0]}
      orientation: {look_at: [0, 0, 0]}
  recipes:
    tree: {plant: {family: conifer, file: ./profile.yaml, species: spruce}}
  set:
    things:
      the tree: {recipe: tree, seed: 1, east: 0, north: 0}
`

func TestVaultDrawRefusesMissingEmbeddedProfile(t *testing.T) {
	scene := authoring.AssetPath("scenes/set.yaml")
	profile := authoring.AssetPath("scenes/profile.yaml")
	doc := authoring.Document{
		Version: 1, World: "test-world", Scene: scene,
		Cameras: map[string]authoring.Camera{
			"underwater": {Name: "native-eye"}},
	}
	directory := t.TempDir()
	diskProfile := filepath.Join(directory, string(profile))
	if err := os.MkdirAll(filepath.Dir(diskProfile), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(diskProfile, []byte("# the profile\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "scene.yaz")
	// The archive carries the scene and not the profile beside it on disk.
	writeVaultTestDocument(t, path, doc, fstest.MapFS{
		string(scene): {Data: []byte(profileScene)}})
	env := envIn(t, context.Background(), directory)
	got := running(Tool(env), "draw", path, "--camera", "underwater", "--dry-run")
	if got.code == 0 || !strings.Contains(got.wrongSaid, `bundled file "scenes/profile.yaml"`) {
		t.Fatalf("expected missing embedded profile refusal, got %+v", got)
	}
}
