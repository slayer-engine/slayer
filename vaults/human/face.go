// Package human connects Vault subject identity to native posed-human framing.
package human

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/framing"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/vaults"
)

// FaceKey identifies the native facial framing region within a subject.
const FaceKey = "face"

const nativeFaceRecipe = "native-human-face-v1"

// ErrFaceUnavailable reports that the subject's face key is hidden.
var ErrFaceUnavailable = errors.New("vault human: face unavailable")

// Sample identifies one authored scene tick and its renderer scene time.
// The caller converts the authored tick using the scene's epoch and tick duration.
type Sample struct {
	Tick vaults.SceneTick
	Time time.Duration
}

// PoseSource supplies the native posed skin and its placement in scene space
// for the specified sample. Use the same pose and placement as the scene.
type PoseSource func(Sample) (*primates.HumanPose, maths.Subspace, error)

// Frame binds a native human subject's face reference to one scene sample.
type Frame struct {
	vault   *vaults.Vault
	subject vaults.ID
	sample  Sample
	pose    PoseSource
}

// Open loads the subject's overlay without sampling any posed geometry.
// scope.Parent is the stable identity of the human and the native skin's
// reference frame. The version identifies the supplied scene and pose recipe.
func Open(ctx context.Context, scope vaults.Scope, version string, sample Sample, store vaults.Store, pose PoseSource) (*Frame, error) {
	if scope.Parent == "" || pose == nil {
		return nil, errors.New("vault human: need a subject ID and native pose source")
	}
	generator := faceGenerator{frame: scope.Parent, tick: sample.Tick}
	v, err := vaults.Open(ctx, scope, version, generator, store)
	if err != nil {
		return nil, err
	}
	return &Frame{vault: v, subject: scope.Parent, sample: sample, pose: pose}, nil
}

// Vault returns the handle for inspecting or editing the face reference.
// Reopen after eviction or to sample another scene tick.
func (f *Frame) Vault() *vaults.Vault { return f.vault }

// Source resolves the visible face before asking for its native pose. The
// source accepts the frame's exact scene time. Use separate frames for other
// samples. The resulting framing pose is placed in scene space.
func (f *Frame) Source(ctx context.Context) framing.Source {
	return func(at time.Duration) (framing.Pose, error) {
		if at != f.sample.Time {
			return framing.Pose{}, fmt.Errorf("vault human: frame scene time is %s, requested %s", f.sample.Time, at)
		}
		if err := ctx.Err(); err != nil {
			return framing.Pose{}, err
		}
		child, found, err := f.vault.Lookup(ctx, FaceKey)
		if err != nil {
			return framing.Pose{}, err
		}
		if !found {
			return framing.Pose{}, ErrFaceUnavailable
		}
		var recipe string
		if err := json.Unmarshal(child.State.Value, &recipe); err != nil || recipe != nativeFaceRecipe {
			return framing.Pose{}, fmt.Errorf("vault human: face %s has an unsupported framing recipe", child.ID)
		}
		if child.State.Epoch != f.sample.Tick || child.State.Frame != f.subject {
			return framing.Pose{}, fmt.Errorf("vault human: face %s belongs to a different tick or subject frame", child.ID)
		}
		pose, root, err := f.pose(f.sample)
		if err != nil {
			return framing.Pose{}, err
		}
		return pose.FeaturePose(root)
	}
}

type faceGenerator struct {
	frame vaults.ID
	tick  vaults.SceneTick
}

// Generate supplies the native face recipe at the declared frame and time.
func (g faceGenerator) Generate(ctx context.Context, _ vaults.Scope, _ string) ([]vaults.Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []vaults.Entry{{Key: FaceKey, State: vaults.TemporalState{
		Epoch: g.tick,
		Frame: g.frame,
		Value: json.RawMessage(`"` + nativeFaceRecipe + `"`),
	}}}, nil
}
