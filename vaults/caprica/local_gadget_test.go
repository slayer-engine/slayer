package caprica

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/vaults/boltstore"
)

func TestSanOnofreVaultSceneCanStageLocalGadgets(t *testing.T) {
	raw, err := os.ReadFile(movedSet(t, "san-onofre/installation.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	scene, err := set.Read(movedSet(t, "san-onofre/installation.yaml"), raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkRenderSource(scene, "site", false); err != nil {
		t.Fatal(err)
	}
}

func TestSanOnofreReactorLocketOpensAssembly(t *testing.T) {
	file, err := os.Open(movedSet(t, "san-onofre/san-onofre.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	store, err := boltstore.New(filepath.Join(t.TempDir(), "vault.db"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := Load(doc, t.TempDir(), store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cat.OpenGadget(t.Context(), "unit-2"); err == nil {
		t.Fatal("opened a group as a gadget")
	}
	locket, err := cat.OpenGadget(t.Context(), "reactor-2")
	if err != nil {
		t.Fatal(err)
	}
	pose, err := locket.PoseAt(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(pose.Parts) < 2000 {
		t.Fatalf("locket has %d parts", len(pose.Parts))
	}
	handle, err := cat.OpenScope(t.Context(), cat.parents["reactor-2"])
	if err != nil {
		t.Fatal(err)
	}
	if err := handle.Delete("reactor-2"); err != nil {
		t.Fatal(err)
	}
	if err := handle.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := cat.OpenGadget(t.Context(), "reactor-2"); err == nil {
		t.Fatal("opened a tombstoned reactor")
	}
}

func TestSanOnofreVaultCatalogResolvesGadgets(t *testing.T) {
	file, err := os.Open(movedSet(t, "san-onofre/san-onofre.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	store, err := boltstore.New(filepath.Join(t.TempDir(), "vault.db"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := Load(doc, t.TempDir(), store)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"site", "unit-2", "reactor-2", "turbine-2", "unit-3", "reactor-3", "turbine-3"} {
		id, found := cat.ID(key)
		if !found || id == "" {
			t.Fatalf("missing ID for %s", key)
		}
		parent := cat.parents[key]
		handle, err := cat.OpenScope(t.Context(), parent)
		if err != nil {
			t.Fatal(err)
		}
		child, found, err := handle.Lookup(t.Context(), key)
		if err != nil || !found {
			t.Fatalf("%s: found %v: %v", key, found, err)
		}
		var payload Payload
		if err := json.Unmarshal(child.State.Value, &payload); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(key, "reactor-") || strings.HasPrefix(key, "turbine-") || key == "site" {
			if payload.Position == nil {
				t.Fatalf("%s has no position", key)
			}
			if key == "turbine-2" && *payload.Position != (maths.Vec{X: -30, Z: 55}) {
				t.Fatalf("turbine-2 position is %v", *payload.Position)
			}
		}
	}
	result, err := cat.Select(t.Context(), "site", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Payloads) < 5 {
		t.Fatalf("site traversal selected only %d entries", len(result.Payloads))
	}
}

func TestSanOnofreVaultCatalogRefusesUnknownGadget(t *testing.T) {
	file, err := os.Open(movedSet(t, "san-onofre/san-onofre.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	entry := doc.Entities["site"]
	entry.Selector = "absent"
	doc.Entities["site"] = entry
	store, err := boltstore.New(filepath.Join(t.TempDir(), "vault.db"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := Load(doc, t.TempDir(), store)
	if err != nil {
		t.Fatal(err)
	}
	root, err := cat.OpenScope(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := root.Lookup(t.Context(), "site"); err == nil {
		t.Fatal("accepted a gadget selector absent from the scene")
	}
}

func TestLocalVaultSceneRejectsMixedBodyPlacements(t *testing.T) {
	raw, err := os.ReadFile(movedSet(t, "san-onofre/installation.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	modified := strings.Replace(string(raw), "unit-2-reactor: {recipe:", "unit-2-reactor: {body: earth, recipe:", 1)
	scene, err := set.Read(movedSet(t, "san-onofre/installation.yaml"), []byte(modified))
	if err != nil {
		return // The set reader refused it before the vault boundary.
	}
	if err := checkRenderSource(scene, "site", false); err == nil {
		t.Fatal("accepted mixed local and body-attached things")
	}
}

func TestSanOnofreVaultBundle(t *testing.T) {
	file, err := os.Open(movedSet(t, "san-onofre/san-onofre.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"site", "reactor", "turbine"} {
		scene, _, camera, err := RenderSource(doc, view)
		if err != nil {
			t.Fatal(err)
		}
		if camera != view || len(scene.Things()) != 5 {
			t.Fatalf("%s: camera %s, %d things", view, camera, len(scene.Things()))
		}
	}
	scene, _, camera, err := RenderSource(doc, "dusk")
	if err != nil {
		t.Fatal(err)
	}
	world, ok := scene.World()
	if camera != "site" || !ok {
		t.Fatalf("dusk: camera %s, world present %t", camera, ok)
	}
	if _, ok := world.OceanSurface(); !ok {
		t.Fatal("dusk scene is missing its ocean surface")
	}
	if _, _, _, err := RenderSource(doc, "absent"); err == nil {
		t.Fatal("accepted an unknown camera")
	}
}
