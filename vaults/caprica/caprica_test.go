package caprica_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/authoring"
	"github.com/slayer-engine/slayer/vaults/boltstore"
	"github.com/slayer-engine/slayer/vaults/caprica"
	"github.com/slayer-engine/slayer/vaults/query"
)

const assetDir = "../../testdata/caprica-binary"

func document(t *testing.T) authoring.Document {
	t.Helper()
	return readDocument(t, "vaults-authoring.yaz")
}

func readDocument(t *testing.T, name string) authoring.Document {
	t.Helper()
	doc, file, err := authoring.OpenYAZ(filepath.Join(assetDir, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return doc
}

type watchedStore struct {
	vaults.Store
	opened  []vaults.Scope
	failure error
}

func (w *watchedStore) Load(ctx context.Context, scope vaults.Scope) (vaults.Snapshot, error) {
	w.opened = append(w.opened, scope)
	return w.Store.Load(ctx, scope)
}

func (w *watchedStore) Commit(ctx context.Context, scope vaults.Scope, rev string, records map[string]vaults.Record) (string, error) {
	if w.failure != nil {
		return "", w.failure
	}
	return w.Store.Commit(ctx, scope, rev, records)
}

func database(t *testing.T, path string) *boltstore.Store {
	t.Helper()
	store, err := boltstore.New(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func openCatalogue(t *testing.T, doc authoring.Document, store vaults.Store) *caprica.Catalog {
	t.Helper()
	catalog, err := caprica.Load(doc, assetDir, store)
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func id(t *testing.T, catalog *caprica.Catalog, key string) vaults.ID {
	t.Helper()
	id, exists := catalog.ID(key)
	if !exists {
		t.Fatalf("no authored ID for %q", key)
	}
	return id
}

func selected(t *testing.T, result caprica.Result, key string) caprica.Selected {
	t.Helper()
	for _, payload := range result.Payloads {
		if payload.Key == key {
			return payload
		}
	}
	t.Fatalf("no selected payload %q", key)
	return caprica.Selected{}
}

func TestAuthoredCatalogueQueriesAcrossScales(t *testing.T) {
	doc := document(t)
	store := &watchedStore{Store: database(t, filepath.Join(t.TempDir(), "caprica.db"))}
	catalog := openCatalogue(t, doc, store)
	selectAt := func(name string, at time.Duration) caprica.Result {
		t.Helper()
		result, err := catalog.Select(t.Context(), name, at)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	transfer := selectAt("transfer", 0)
	if transfer.Anchor != "" || len(transfer.InitialMedia) != 0 {
		t.Fatalf("unexpected transfer anchor or initial medium: %q, %v", transfer.Anchor, transfer.InitialMedia)
	}
	for _, key := range []string{"school", "school-two", "school-three", "flock"} {
		parent := id(t, catalog, key)
		if !slices.Contains(transfer.Deferred, parent) || slices.Contains(store.opened, vaults.Scope{World: doc.World, Parent: parent}) {
			t.Fatalf("transfer opened a fine scope or failed to defer it: %s", key)
		}
	}
	if known := selected(t, transfer, "pair"); known.Roles&query.Light == 0 {
		t.Fatalf("binary light dependency missing: %+v", known)
	}
	if known := selected(t, transfer, "crown-cyan-01"); known.AtPosition == nil {
		t.Fatalf("authored aurora wisp position missing: %+v", known)
	}
	if known := selected(t, transfer, "pilgrim-north"); known.Scope.Parent != id(t, catalog, "pilgrim") {
		t.Fatalf("comet fragment lost its parent: %+v", known)
	}
	first := selected(t, transfer, "caprica")
	laterTransfer := selectAt("transfer", time.Hour)
	later := selected(t, laterTransfer, "caprica")
	for _, key := range []string{"ocean", "caprica-city-01", "school", "caprica-tank-art-key"} {
		if selected(t, transfer, key).AtPosition == nil || selected(t, laterTransfer, key).AtPosition != nil {
			t.Fatalf("fixed-epoch attachment %q did not become unknown at elapsed time", key)
		}
	}
	if first.ID != later.ID || first.AtPosition == nil || later.AtPosition == nil || *first.AtPosition == *later.AtPosition {
		t.Fatalf("elapsed orbit lost identity or failed to move: %+v and %+v", first, later)
	}

	city := selectAt("local-city", 0)
	if selected(t, city, "caprica-city-01").Payload.Scale != vaults.ScaleTerrestrial || selected(t, city, "caprica-city-pad").AtPosition == nil || selected(t, city, "caprica").AtPosition == nil {
		t.Fatal("city view lost its authored scale, footing or parent payload")
	}
	flock := selectAt("azure-flock", 0)
	for _, key := range []string{"azure-flock-art-key", "azure-flock-art-fill", "azure-flock-art-rim"} {
		if selected(t, flock, key).Roles != query.Light {
			t.Fatalf("flock view lost light %q", key)
		}
	}
	store.opened = nil
	underwater := selectAt("underwater", 0)
	if underwater.Anchor != id(t, catalog, "ocean") || len(underwater.InitialMedia) != 1 || underwater.InitialMedia[0].Index != 1.333 {
		t.Fatalf("unexpected underwater anchor or medium: %q, %+v", underwater.Anchor, underwater.InitialMedia)
	}
	for _, distant := range []string{"azure", "flock", "amber", "pilgrim"} {
		if slices.Contains(store.opened, vaults.Scope{World: doc.World, Parent: id(t, catalog, distant)}) {
			t.Fatalf("underwater opened unrelated scope %q", distant)
		}
	}
	members := make(map[vaults.ID]bool)
	for _, payload := range underwater.Payloads {
		if payload.Payload.Kind != "fish" {
			continue
		}
		if !payload.Procedural || members[payload.ID] || payload.Payload.Species != "pacific-sardine" || payload.AtPosition != nil {
			t.Fatalf("unexpected fish slot: %+v", payload)
		}
		members[payload.ID] = true
	}
	if len(members) != 600 {
		t.Fatalf("got %d scoped fish slots, want 600", len(members))
	}
	if selected(t, underwater, "caprica-tank-art-key").Roles != query.Light {
		t.Fatal("underwater view lost its separate authored key light")
	}
	if selected(t, underwater, "pair").Roles != query.Light {
		t.Fatal("underwater catalogue lost its world-root light dependency")
	}
	if _, err := catalog.Select(t.Context(), "underwater", time.Second); err == nil {
		t.Fatal("underwater query accepted an unsupported changed epoch")
	}
}

func TestDurablePinConflictAndFailedCommitThroughCatalogue(t *testing.T) {
	ctx := t.Context()
	doc := document(t)
	path := filepath.Join(t.TempDir(), "caprica.db")
	base := database(t, path)
	store := &watchedStore{Store: base}
	catalog := openCatalogue(t, doc, store)
	pin, err := catalog.CommitPin(ctx, "first-school")
	if err != nil || pin != id(t, catalog, "school") {
		t.Fatalf("commit pin = %q, %v", pin, err)
	}

	parent := id(t, catalog, "school")
	open := func(cat *caprica.Catalog) *vaults.Vault {
		t.Helper()
		handle, err := cat.OpenScope(ctx, parent)
		if err != nil {
			t.Fatal(err)
		}
		return handle
	}
	first, stale := open(catalog), open(catalog)
	fishKey := "fish-001"
	procedural, exists, err := first.Lookup(ctx, fishKey)
	if err != nil || !exists || !procedural.Procedural {
		t.Fatalf("missing procedural fish: %+v, %v", procedural, err)
	}
	var original caprica.Payload
	if err := json.Unmarshal(procedural.State.Value, &original); err != nil {
		t.Fatal(err)
	}
	put := func(handle *vaults.Vault, position maths.Vec) {
		t.Helper()
		entry, err := (caprica.Payload{
			Kind: "fish", Selector: "caprica-shoal-01", Species: "pacific-sardine",
			Position: &position, Seed: original.Seed, Roles: query.Primary,
		}).Entry(fishKey, 9*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if err := handle.Put(entry); err != nil {
			t.Fatal(err)
		}
	}
	// This override is test data. The existing school layout has no per-fish
	// Vaults placement or animation integration.
	want := maths.V(0.000991, 6.549995, -0.004999)
	put(first, want)
	put(stale, maths.V(1, 2, 3))
	store.failure = errors.New("synthetic storage failure")
	if err := first.Commit(ctx); !errors.Is(err, store.failure) || !first.Dirty() {
		t.Fatalf("failed commit = %v, dirty=%v", err, first.Dirty())
	}
	if err := first.Evict(); !errors.Is(err, vaults.ErrDirty) {
		t.Fatalf("dirty eviction = %v", err)
	}
	snapshot, err := base.Load(ctx, vaults.Scope{World: doc.World, Parent: parent})
	if err != nil || len(snapshot.Records) != 0 {
		t.Fatalf("failed commit persisted %+v, %v", snapshot, err)
	}
	store.failure = nil
	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := stale.Commit(ctx); !errors.Is(err, vaults.ErrConflict) || !stale.Dirty() {
		t.Fatalf("stale commit = %v, dirty=%v", err, stale.Dirty())
	}
	if err := first.Evict(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := first.Lookup(ctx, fishKey); !errors.Is(err, vaults.ErrEvicted) {
		t.Fatalf("read from evicted handle = %v", err)
	}

	generator := doc.Generators["school-fish"]
	generator.Version = "trial-v2"
	doc.Generators["school-fish"] = generator
	reopened := openCatalogue(t, doc, database(t, path))
	result, err := reopened.Select(ctx, "underwater", 0)
	if err != nil {
		t.Fatal(err)
	}
	if selected(t, result, "school").Procedural {
		t.Fatal("authored pin was not durable")
	}
	for _, row := range result.Payloads {
		if row.ID != procedural.ID {
			continue
		}
		if row.Procedural || row.AtPosition == nil || *row.AtPosition != want || row.StateTick != 9*time.Second || row.Payload.Seed != original.Seed {
			t.Fatalf("reopened overlay lost the stored position, source or tick: %+v", row)
		}
		return
	}
	t.Fatal("fish changed identity or vanished after reopening")
}

func TestCatalogueRefusesExcessiveRoster(t *testing.T) {
	doc := document(t)
	spec := doc.Generators["school-fish"]
	count := ^uint32(0)
	spec.Count = &count
	doc.Generators["school-fish"] = spec
	store := database(t, filepath.Join(t.TempDir(), "caprica.db"))
	if _, err := caprica.Load(doc, assetDir, store); err == nil {
		t.Fatal("catalogue accepted an excessive fish roster")
	}
}

func TestInlineCatalogueReadsEmbeddedProfilesWithoutDiskFallback(t *testing.T) {
	doc := readDocument(t, "vaults-authoring-inline.yaz")
	store := database(t, filepath.Join(t.TempDir(), "caprica.db"))
	catalog, err := caprica.Load(doc, filepath.Join(t.TempDir(), "no-backing-files"), store)
	if err != nil {
		t.Fatal(err)
	}
	result, err := catalog.Select(t.Context(), "underwater", 0)
	if err != nil {
		t.Fatal(err)
	}
	if selected(t, result, "fish-001").Payload.Species != "pacific-sardine" {
		t.Fatal("inline catalogue lost the nested fish profile")
	}
	const glideProfile = "testdata/caprica-binary/hatz-glide.yaml"
	if _, ok := doc.Files[glideProfile]; !ok {
		t.Fatal("inline fixture does not contain the expected profile")
	}
	delete(doc.Files, glideProfile)
	// A compatible original profile exists in this backing directory. The
	// inline-only path must still report the missing bundled reference.
	_, err = caprica.Load(doc, "../..", store)
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), glideProfile) {
		t.Fatalf("missing inline profile error = %v", err)
	}
}

func TestStoredLocalCoordinatesRemainUnknownInWorldQuery(t *testing.T) {
	doc := document(t)
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	parent := id(t, catalog, "school")
	handle, err := catalog.OpenScope(t.Context(), parent)
	if err != nil {
		t.Fatal(err)
	}
	position, radius := maths.V(20, 40, 60), 1.0
	entry, err := (caprica.Payload{
		Kind: "fish", Roles: query.Primary, Position: &position, Radius: &radius,
	}).Entry("framed-pin", 0)
	if err != nil {
		t.Fatal(err)
	}
	entry.State.Frame = parent
	if err := handle.Put(entry); err != nil {
		t.Fatal(err)
	}
	if err := handle.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	result, err := catalog.Select(t.Context(), "underwater", 0)
	if err != nil {
		t.Fatal(err)
	}
	row := selected(t, result, "framed-pin")
	if row.StateFrame != parent || row.AtPosition != nil || row.Payload.Position == nil || *row.Payload.Position != position || row.Roles != query.Primary {
		t.Fatalf("local pin geometry leaked into world coordinates: %+v", row)
	}
}

func TestGeneratorVersionAffectsSlotSeedNotIdentityOrRendererSeed(t *testing.T) {
	doc := document(t)
	store := database(t, filepath.Join(t.TempDir(), "caprica.db"))
	get := func() caprica.Selected {
		t.Helper()
		catalog := openCatalogue(t, doc, store)
		result, err := catalog.Select(t.Context(), "underwater", 0)
		if err != nil {
			t.Fatal(err)
		}
		return selected(t, result, "fish-001")
	}
	before := get()
	spec := doc.Generators["school-fish"]
	spec.Version = "trial-v2"
	doc.Generators["school-fish"] = spec
	after := get()
	if before.ID != after.ID || before.Payload.Seed == after.Payload.Seed ||
		before.Payload.RendererSeed == nil || after.Payload.RendererSeed == nil ||
		*before.Payload.RendererSeed != *spec.Seed || *after.Payload.RendererSeed != *spec.Seed {
		t.Fatalf("generator version changed stable identity/renderer seed or kept old slot seed: %+v %+v", before, after)
	}
}

func TestCatalogueRefusesBodySelectorFromWrongSubtype(t *testing.T) {
	doc := document(t)
	entity := doc.Entities["caprica"]
	entity.Selector = "pilgrim"
	doc.Entities["caprica"] = entity
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	if _, err := catalog.Select(t.Context(), "transfer", 0); err == nil || !strings.Contains(err.Error(), "cannot use body") {
		t.Fatalf("wrong-subtype selector error = %v", err)
	}
}

func TestExplicitDependenciesOverrideCatalogueDeferralAndLightMask(t *testing.T) {
	doc := document(t)
	world := doc.Cameras["transfer"]
	world.Dependencies = []string{"flyer-01"}
	doc.Cameras["transfer"] = world
	local := doc.Cameras["underwater"]
	local.Dependencies = []string{"pair"}
	doc.Cameras["underwater"] = local
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	transfer, err := catalog.Select(t.Context(), "transfer", 0)
	if err != nil {
		t.Fatal(err)
	}
	if row := selected(t, transfer, "flyer-01"); row.AtPosition == nil || !slices.Contains(transfer.Deferred, id(t, catalog, "flock")) {
		t.Fatalf("transfer lost the explicit flyer or expanded its whole scope: %+v", row)
	}
	underwater, err := catalog.Select(t.Context(), "underwater", 0)
	if err != nil {
		t.Fatal(err)
	}
	wantRoles := query.Primary | query.Light | query.Shadow | query.Secondary
	if pair := selected(t, underwater, "pair"); pair.Roles != wantRoles {
		t.Fatalf("explicit binary roles = %v, want %v", pair.Roles, wantRoles)
	}
}

func TestCameraAttachmentGuardUsesActualCameraBody(t *testing.T) {
	doc := document(t)
	camera := doc.Cameras["underwater"]
	camera.Anchor = []string{"azure"}
	doc.Cameras["underwater"] = camera
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	if _, err := catalog.Select(t.Context(), "underwater", time.Second); err == nil || !strings.Contains(err.Error(), "fixed-epoch attachment") {
		t.Fatalf("orbiting camera bypassed its authored clock: %v", err)
	}
}

func TestCatalogueRefusesActorSelectorFromWrongSubtype(t *testing.T) {
	for key, selector := range map[string]string{
		"caprica-city-01": "flyer-01",
		"school":          "flyer-01",
		"flyer-01":        "caprica-shoal-01",
	} {
		t.Run(key, func(t *testing.T) {
			doc := document(t)
			entity := doc.Entities[key]
			entity.Selector = selector
			doc.Entities[key] = entity
			catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
			view := "transfer"
			if key == "flyer-01" {
				view = "azure-flock"
			}
			if _, err := catalog.Select(t.Context(), view, 0); err == nil || !strings.Contains(err.Error(), "cannot use actor") {
				t.Fatalf("wrong-subtype selector error = %v", err)
			}
		})
	}
}

func TestWorldFrameOverrideOfFixedAttachmentAtMatchingTick(t *testing.T) {
	doc := document(t)
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	handle, err := catalog.OpenScope(t.Context(), id(t, catalog, "caprica"))
	if err != nil {
		t.Fatal(err)
	}
	position := maths.V(1, 2, 3)
	matching := time.Minute
	entry, err := (caprica.Payload{Kind: "city", Roles: query.Shadow, Position: &position}).Entry("caprica-city-01", matching)
	if err != nil {
		t.Fatal(err)
	}
	if err := handle.Put(entry); err != nil {
		t.Fatal(err)
	}
	if err := handle.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Duration{0, matching, 2 * matching} {
		result, err := catalog.Select(t.Context(), "transfer", at)
		if err != nil {
			t.Fatal(err)
		}
		placed := selected(t, result, "caprica-city-01").AtPosition
		if (at == matching && (placed == nil || *placed != position)) || (at != matching && placed != nil) {
			t.Fatalf("fixed attachment override at %v = %v", at, placed)
		}
	}
}

func TestExplicitDependencyRejectsUnknownStoredRoles(t *testing.T) {
	doc := document(t)
	camera := doc.Cameras["transfer"]
	camera.Dependencies = []string{"flyer-01"}
	doc.Cameras["transfer"] = camera
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	flock := id(t, catalog, "flock")
	handle, err := catalog.OpenScope(t.Context(), flock)
	if err != nil {
		t.Fatal(err)
	}
	entry := vaults.Entry{Key: "flyer-01", State: vaults.TemporalState{
		Value: json.RawMessage(`{"kind":"flyer","roles":128}`),
	}}
	if err := handle.Put(entry); err != nil {
		t.Fatal(err)
	}
	if err := handle.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	result, err := catalog.Select(t.Context(), "transfer", 0)
	if err == nil || !strings.Contains(err.Error(), "unknown roles") || len(result.Payloads) != 0 {
		t.Fatalf("invalid explicit role mask returned a result or wrong error: %v, %v", result.Payloads, err)
	}
}

func TestCatalogueFishRosterMustMatchAuthoredSchoolCount(t *testing.T) {
	doc := document(t)
	generator := doc.Generators["school-fish"]
	count := *generator.Count - 1
	generator.Count = &count
	doc.Generators["school-fish"] = generator
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	if _, err := catalog.Select(t.Context(), "underwater", 0); err == nil || !strings.Contains(err.Error(), "species, seed and count") {
		t.Fatalf("mismatched school roster error = %v", err)
	}
}

func TestOrbitalPreviewMovesCameraAndSchoolAnchorsTogether(t *testing.T) {
	doc := document(t)
	doc.Pins["native-planet"] = authoring.Pin{Entity: "caprica"}
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	pinnedSchool, err := catalog.CommitPin(t.Context(), "first-school")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.CommitPin(t.Context(), "native-planet"); err != nil {
		t.Fatal(err)
	}
	preview := func(name string, at time.Duration) caprica.Result {
		t.Helper()
		result, err := catalog.SelectOrbitalPreview(t.Context(), name, at)
		if err != nil {
			t.Fatal(err)
		}
		if !result.OrbitalPreview {
			t.Fatal("orbital model is missing from receipt")
		}
		return result
	}
	elapsed := time.Hour
	worldBefore, worldAfter := preview("transfer", 0), preview("transfer", elapsed)
	nearBefore, nearAfter := preview("underwater", 0), preview("underwater", elapsed)
	if worldBefore.CameraPosition != worldAfter.CameraPosition || nearBefore.Anchor != nearAfter.Anchor {
		t.Fatal("static transfer camera or underwater anchor identity changed")
	}
	bodyBefore := selected(t, worldBefore, "caprica")
	bodyAfter := selected(t, worldAfter, "caprica")
	if bodyBefore.ID != bodyAfter.ID || bodyBefore.AtPosition == nil || bodyAfter.AtPosition == nil {
		t.Fatal("lost Caprica's orbital position or stable identity")
	}
	delta := bodyAfter.AtPosition.Sub(*bodyBefore.AtPosition)
	if delta.Len() == 0 {
		t.Fatal("chosen elapsed time did not move Caprica")
	}
	assertDelta := func(label string, start, end maths.Vec) {
		t.Helper()
		const toleranceWorldUnits = 1e-10
		if end.Sub(start).Sub(delta).Len() > toleranceWorldUnits {
			t.Fatalf("%s did not move by Caprica's orbital delta", label)
		}
	}
	assertDelta("underwater camera", nearBefore.CameraPosition, nearAfter.CameraPosition)
	for _, key := range []string{"ocean", "caprica-tank-floor", "school", "school-two", "school-three"} {
		before, after := selected(t, nearBefore, key), selected(t, nearAfter, key)
		if before.ID != after.ID || before.Payload.Seed != after.Payload.Seed || before.AtPosition == nil || after.AtPosition == nil {
			t.Fatalf("%s changed identity or seed, or lost its placement", key)
		}
		if key == "school" && (before.ID != pinnedSchool || before.Procedural || after.Procedural) {
			t.Fatal("preview did not preserve the durable first-school pin")
		}
		assertDelta(key, *before.AtPosition, *after.AtPosition)
	}
	if selected(t, nearAfter, "caprica-tank-art-key").AtPosition != nil {
		t.Fatal("preview moved an absolute epoch-only lighting cue")
	}
	seen := make(map[vaults.ID]uint64)
	for _, row := range nearBefore.Payloads {
		if row.Payload.Kind == "fish" {
			seen[row.ID] = row.Payload.Seed
		}
	}
	if len(seen) != 600 {
		t.Fatalf("preview returned %d fish slots", len(seen))
	}
	for _, row := range nearAfter.Payloads {
		if row.Payload.Kind != "fish" {
			continue
		}
		seed, known := seen[row.ID]
		if !known || row.Payload.Seed != seed || row.AtPosition != nil {
			t.Fatalf("unknown fish placement was invented or a trait changed: %+v", row)
		}
		delete(seen, row.ID)
	}
	if len(seen) != 0 {
		t.Fatalf("lost %d authored fish identities", len(seen))
	}
	if _, err := catalog.Select(t.Context(), "underwater", elapsed); err == nil {
		t.Fatal("normal catalogue unexpectedly bypassed the fixed-epoch check")
	}
}

func TestOrbitalPreviewRefusesChangedOrHiddenNativeAnchor(t *testing.T) {
	for _, hide := range []bool{false, true} {
		name := "replace orbit"
		if hide {
			name = "hide planet"
		}
		t.Run(name, func(t *testing.T) {
			doc := document(t)
			catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
			root, err := catalog.OpenScope(t.Context(), "")
			if err != nil {
				t.Fatal(err)
			}
			if hide {
				err = root.Delete("caprica")
			} else {
				position := maths.V(30000, 0, 0)
				entry, makeErr := (caprica.Payload{
					Kind: "planet", Roles: query.Primary | query.Shadow, Position: &position,
				}).Entry("caprica", 0)
				if makeErr != nil {
					t.Fatal(makeErr)
				}
				err = root.Put(entry)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := root.Commit(t.Context()); err != nil {
				t.Fatal(err)
			}
			_, err = catalog.SelectOrbitalPreview(t.Context(), "underwater", time.Hour)
			if err == nil || !strings.Contains(err.Error(), "orbital preview cannot use") {
				t.Fatalf("preview used a shadowed native anchor: %v", err)
			}
			if !hide {
				_, err = catalog.SelectOrbitalPreview(t.Context(), "transfer", time.Hour)
				if err == nil || !strings.Contains(err.Error(), "changed orbit") {
					t.Fatalf("transfer preview used a changed native orbital anchor: %v", err)
				}
			}
		})
	}
}

func TestFixedEpochUsesActualAttachmentRatherThanCatalogueParent(t *testing.T) {
	doc := document(t)
	school := doc.Entities["school"]
	school.Parent = "azure"
	doc.Entities["school"] = school
	catalog := openCatalogue(t, doc, database(t, filepath.Join(t.TempDir(), "caprica.db")))
	for _, elapsed := range []time.Duration{0, time.Hour} {
		result, err := catalog.Select(t.Context(), "transfer", elapsed)
		if err != nil {
			t.Fatal(err)
		}
		row := selected(t, result, "school")
		if row.Payload.AttachmentBody != "caprica" || (row.AtPosition == nil) != (elapsed != 0) {
			t.Fatalf("school position at %v used its catalogue parent: %+v", elapsed, row)
		}
	}
}
