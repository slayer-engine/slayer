package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/framing"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/human"
)

type stagedFace struct {
	pose *primates.HumanPose
	skin *thing.Thing
}

// captureFace records the selected bioform pose for camera fitting.
func (stage *staging) captureFace(each set.Thing, made kept, start int) {
	fit, selected := stage.recipes.FaceCamera(stage.given.camera)
	_, spins := each.PartSpin()
	if !selected || fit.Subject != each.Name() || made.humanPose == nil || made.deform != nil ||
		spins || start >= len(stage.world.Things) {
		return
	}
	stage.faceSubject = &stagedFace{pose: made.humanPose, skin: stage.world.Things[start]}
}

// faceEye fits the requested camera to the captured face subject.
func (stage *staging) faceEye(intent set.FaceCamera) (maths.Subspace, error) {
	subject := stage.faceSubject
	if subject == nil {
		return maths.Subspace{}, fmt.Errorf("face camera: %q needs a staged static native human skin", intent.Subject)
	}
	if len(stage.deformations) > 0 || len(stage.fronts) > 0 || len(stage.beds) > 0 {
		return maths.Subspace{}, errors.New("face camera requires a world with fixed surface geometry")
	}
	given := &stage.given
	at := given.at
	// Authored set staging uses scene elapsed time, with one nanosecond per tick.
	sample := human.Sample{Tick: vaults.SceneTick(at.Nanoseconds()), Time: at}
	root := vaults.Scope{World: intent.World}
	scope := vaults.Scope{World: root.World, Parent: vaults.Identify(root, intent.Subject)}
	ctx := context.Background()
	if given.steps != nil {
		ctx = given.steps.stop
	}
	frame, err := human.Open(ctx, scope, "authored-native-human-v1", sample, authoredFaceStore{},
		func(human.Sample) (*primates.HumanPose, maths.Subspace, error) {
			return subject.pose, subject.skin.At(at), nil
		})
	if err != nil {
		return maths.Subspace{}, err
	}
	defer frame.Vault().Evict()

	source := frame.Source(ctx)
	if intent.VisibleFraction > 0 {
		sight, err := trace.SurfaceSight(stage.world, subject.skin, at)
		if err != nil {
			return maths.Subspace{}, err
		}
		nativeSource := source
		source = func(at time.Duration) (framing.Pose, error) {
			pose, err := nativeSource(at)
			pose.SurfaceSight = sight
			return pose, err
		}
	}
	wide := given.wide * maths.Degree
	if !given.said.wide && intent.Wide > 0 {
		wide = intent.Wide
	}
	tracker, err := framing.New(framing.Request{Source: source, View: intent.View, Settings: framing.Settings{
		Aspect: float64(given.width) / float64(given.height),
		Wide:   wide,
		Features: framing.FeatureSettings{
			Width: given.width, Height: given.height, MinSpan: intent.MinSpan,
			MaxAngle: intent.MaxAngle, MinVisibleFraction: intent.VisibleFraction,
		},
	}})
	if err != nil {
		return maths.Subspace{}, err
	}
	shot, err := tracker.At(at)
	if err != nil {
		return maths.Subspace{}, err
	}
	given.wide = shot.Wide() / maths.Degree
	given.faceFitted = true
	return shot.Eye(), nil
}

// Authored camera resolution reads procedural face identity without creating a
// database. Explicitly managed overlays use vaults/human.Open with a real store.
type authoredFaceStore struct{}

// Load provides an empty overlay for an authored face camera.
func (authoredFaceStore) Load(ctx context.Context, _ vaults.Scope) (vaults.Snapshot, error) {
	return vaults.Snapshot{}, ctx.Err()
}

// Commit refuses edits to the face camera’s read-only staging store.
func (authoredFaceStore) Commit(context.Context, vaults.Scope, string, map[string]vaults.Record) (string, error) {
	return "", errors.New("authored face camera store is read-only")
}
