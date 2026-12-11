package school_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/boltstore"
	"github.com/slayer-engine/slayer/vaults/school"
)

func TestFishIdentityAndCommittedOverlay(t *testing.T) {
	ctx := context.Background()
	scope := vaults.Scope{World: "ocean", Parent: "school-a"}
	s, frame := openSchool(t, scope)
	key := school.FishKey(2)
	before := lookup(t, frame, key)
	if err := frame.Vault().Evict(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Transmission(ctx, frame, lengths, 2); !errors.Is(err, school.ErrUnproven) {
		t.Fatalf("evicted frame: %v", err)
	}
	store := openStore(t)
	frame, err := s.Open(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	again := lookup(t, frame, key)
	if before.ID != again.ID || string(before.State.Value) != string(again.State.Value) {
		t.Fatalf("reopened fish changed: %+v vs %+v", before, again)
	}
	_, other := openSchool(t, vaults.Scope{World: scope.World, Parent: "school-b"})
	elsewhere := lookup(t, other, key)
	if elsewhere.ID == before.ID || body(t, elsewhere).Bounds == body(t, before).Bounds {
		t.Fatal("distinct school paths did not affect both identity and generation")
	}
	if err := frame.Vault().Delete(key); err != nil {
		t.Fatal(err)
	}
	if err := frame.Vault().Evict(); !errors.Is(err, vaults.ErrDirty) {
		t.Fatalf("dirty eviction: %v", err)
	}
	if _, err := s.Transmission(ctx, frame, lengths, 2); !errors.Is(err, school.ErrUnproven) {
		t.Fatalf("dirty overlay: %v", err)
	}
	if err := frame.Vault().Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := frame.Vault().Evict(); err != nil {
		t.Fatal(err)
	}
	frame, err = s.Open(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	if _, found, err := frame.Vault().Lookup(ctx, key); err != nil || found {
		t.Fatalf("reopened tombstone: %v, %v", found, err)
	}
	if _, err := s.Transmission(ctx, frame, lengths, 2); !errors.Is(err, school.ErrUnproven) {
		t.Fatalf("persisted overlay: %v", err)
	}
}

var layers = []school.Layer{{MaxZ: 1, Extinction: .1}, {MaxZ: 2, Extinction: .4}}
var lengths = []school.Range{{Min: 1, Max: 1}, {Min: 1, Max: 1}}

func TestHeterogeneousTransmissionEnclosesRefinedRays(t *testing.T) {
	s, frame := openSchool(t, vaults.Scope{World: "ocean", Parent: "school-a"})
	ctx := context.Background()
	proof, err := s.Transmission(ctx, frame, lengths, 2)
	if err != nil || proof.Min <= 0 || proof.Min > proof.Max || proof.Max >= 1 {
		t.Fatalf("proof %+v, %v", proof, err)
	}
	children, err := frame.Vault().List(ctx)
	if err != nil || len(children) != 8 {
		t.Fatalf("opened school: %v, %v", children, err)
	}
	if exact := math.Exp(-(.1 + .4)); exact < proof.Min || exact > proof.Max {
		t.Fatalf("miss ray %g outside %+v", exact, proof)
	}
	lastX := s.Bounds().Min.X
	for i, child := range children {
		fish := body(t, child)
		b := fish.Bounds
		if b.Min.X > b.Max.X || b.Min.Y > b.Max.Y || b.Min.Z > b.Max.Z || b.Min.X < lastX || b.Max.X > s.Bounds().Max.X ||
			b.Min.Y < s.Bounds().Min.Y || b.Max.Y > s.Bounds().Max.Y ||
			b.Min.Z < s.Bounds().Min.Z || b.Max.Z > s.Bounds().Max.Z {
			t.Fatalf("non-conservative fish bounds %d: %+v", i, b)
		}
		lastX = b.Max.X
		// A vertical center ray intersects this fish alone and traverses
		// one meter of each of the two different water layers.
		exact := math.Exp(-(.1 + .4 + fish.Extinction*(b.Max.Z-b.Min.Z)))
		if exact < proof.Min || exact > proof.Max {
			t.Fatalf("fish %d ray %g outside %+v", i, exact, proof)
		}
	}
}

// opened is how many nodes a refining of the school opened, for an asker
// of fine pixels a few metres off.
func opened(t *testing.T, s *school.School, frame *school.Frame, ask school.Asker, budget scrooge.Budget) scrooge.Spent {
	t.Helper()
	spent, err := s.Refine(context.Background(), frame, ask, budget)
	if err != nil {
		t.Fatal(err)
	}
	return spent
}

func TestSchoolIsOpenedOnlyWhereTheToleranceAndThePictureAsk(t *testing.T) {
	s, frame := openSchool(t, vaults.Scope{World: "ocean", Parent: "school-a"})
	ask := school.Asker{
		At:      scrooge.Footprint{From: maths.V(1, 1, 10), Spread: .01},
		Lengths: lengths, Layers: 2, MaxAbsErr: .3, MaxRelErr: .5,
	}
	if spent := opened(t, s, frame, ask, scrooge.Budget{}); spent.Opened != 0 || spent.Held != 1 {
		t.Fatalf("loose tolerance: %+v", spent)
	}
	ask.MaxAbsErr = .001
	if spent := opened(t, s, frame, ask, scrooge.Budget{}); spent.Opened != 1 || spent.Held != 9 {
		t.Fatalf("strict tolerance: %+v", spent)
	}
	far := ask
	far.At.Spread = 10
	if spent := opened(t, s, frame, far, scrooge.Budget{}); spent.Opened != 0 {
		t.Fatalf("a picture too coarse to show a fish opened the school: %+v", spent)
	}
	ask.Lengths = nil
	if spent := opened(t, s, frame, ask, scrooge.Budget{}); spent.Opened != 1 {
		t.Fatalf("missing path envelope: %+v", spent)
	}
	ask.Lengths, ask.Layers = lengths, 1
	if spent := opened(t, s, frame, ask, scrooge.Budget{}); spent.Opened != 1 {
		t.Fatalf("layer budget: %+v", spent)
	}
	if spent := opened(t, s, frame, ask, scrooge.Budget{Opens: 1, Nodes: 5}); spent.Held > 5 {
		t.Fatalf("node budget: %+v", spent)
	}
}

func TestRefineStopsWhenCancelled(t *testing.T) {
	s, frame := openSchool(t, vaults.Scope{World: "ocean", Parent: "school-a"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Refine(ctx, frame, school.Asker{}, scrooge.Budget{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled refining: %v", err)
	}
}

func openStore(t *testing.T) *boltstore.Store {
	t.Helper()
	store, err := boltstore.New(filepath.Join(t.TempDir(), "vault.db"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func openSchool(t *testing.T, scope vaults.Scope) (*school.School, *school.Frame) {
	t.Helper()
	bounds := maths.Box{Max: maths.V(2, 2, 2)}
	s, err := school.New(scope, "v1", bounds, 8, .2, layers)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := s.Open(context.Background(), openStore(t))
	if err != nil {
		t.Fatal(err)
	}
	return s, frame
}

func lookup(t *testing.T, frame *school.Frame, key string) vaults.Child {
	t.Helper()
	child, found, err := frame.Vault().Lookup(context.Background(), key)
	if !found || err != nil {
		t.Fatalf("lookup %q: %v, %v", key, found, err)
	}
	return child
}

func body(t *testing.T, child vaults.Child) school.Fish {
	t.Helper()
	var fish school.Fish
	if err := json.Unmarshal(child.State.Value, &fish); err != nil {
		t.Fatal(err)
	}
	return fish
}
