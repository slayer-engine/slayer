package human_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/framing"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/boltstore"
	"github.com/slayer-engine/slayer/vaults/human"
)

func TestNativeFaceThroughVault(t *testing.T) {
	ctx := context.Background()
	store, err := boltstore.New(filepath.Join(t.TempDir(), "face.db"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	sample := human.Sample{Tick: 12, Time: 480 * time.Millisecond}
	world := vaults.Scope{World: "rehearsal"}
	scope := vaults.Scope{World: world.World, Parent: vaults.Identify(world, "speaker")}
	body, err := primates.NewHuman(primates.AdultHuman())
	if err != nil {
		t.Fatal(err)
	}
	sceneRoot := maths.NewSubspace(maths.V(3, 2, -1), maths.Rotation(maths.YAxis, .3), 2)
	calls := 0
	provide := func(at human.Sample) (*primates.HumanPose, maths.Subspace, error) {
		calls++
		if at != sample {
			t.Fatalf("native pose requested at %v, want %v", at, sample)
		}
		pose, err := body.Pose(skeleton.Pose{}.With("head", skeleton.NewTurn(maths.YAxis, .2)))
		return pose, sceneRoot, err
	}
	open := func(version string, at human.Sample) *human.Frame {
		t.Helper()
		frame, err := human.Open(ctx, scope, version, at, store, provide)
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
	checkFace := func(frame *human.Frame, at human.Sample) {
		t.Helper()
		child, found, err := frame.Vault().Lookup(ctx, human.FaceKey)
		if err != nil || !found || !child.Procedural || child.ID != vaults.Identify(scope, human.FaceKey) ||
			child.State.Epoch != at.Tick || child.State.Frame != scope.Parent {
			t.Fatalf("face child = %+v, found %t, err %v", child, found, err)
		}
	}

	frame := open("rehearsal-v1", sample)
	checkFace(frame, sample)
	source := frame.Source(ctx)
	if _, err := source(0); err == nil || calls != 0 {
		t.Fatalf("wrong-time lookup sampled native pose: calls = %d, err = %v", calls, err)
	}
	tracker, err := framing.New(framing.Request{
		Source: source,
		View:   framing.Front,
		Settings: framing.Settings{Aspect: 1.5, Features: framing.FeatureSettings{
			Width: 600, Height: 400, MinSpan: 12, MaxAngle: .4,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	shot, err := tracker.At(sample.Time)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(shot.FeatureSpans()) != 4 || shot.Target().Y < 4.5 {
		t.Fatalf("unexpected face framing: calls = %d, spans = %v, target = %v", calls, shot.FeatureSpans(), shot.Target())
	}

	if err := frame.Vault().Evict(); err != nil {
		t.Fatal(err)
	}
	if _, err := source(sample.Time); !errors.Is(err, vaults.ErrEvicted) {
		t.Fatalf("evicted frame: %v", err)
	}
	later := human.Sample{Tick: 13, Time: 520 * time.Millisecond}
	frame = open("rehearsal-v2", later)
	checkFace(frame, later)
	if err := frame.Vault().Delete(human.FaceKey); err != nil {
		t.Fatal(err)
	}
	if err := frame.Vault().Evict(); !errors.Is(err, vaults.ErrDirty) {
		t.Fatalf("dirty frame eviction: %v", err)
	}
	if err := frame.Vault().Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := frame.Vault().Evict(); err != nil {
		t.Fatal(err)
	}
	frame = open("rehearsal-v3", sample)
	if _, err := frame.Source(ctx)(sample.Time); !errors.Is(err, human.ErrFaceUnavailable) || calls != 1 {
		t.Fatalf("durable tombstone: calls = %d, err = %v", calls, err)
	}
}
