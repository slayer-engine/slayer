// Package gadget exposes gadget geometry references through a Vault scope.
package gadget

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/slayer-engine/manufactory/gadgets/assembly"
	"github.com/slayer-engine/slayer/vaults"
)

const Key = "mechanism"

// Locket binds one stable gadget identity and recipe revision to a provider.
// The provider owns its meshes and remains independent of the Vault.
type Locket struct {
	handle   *vaults.Vault
	provider assembly.Provider
	recipe   string
	subject  vaults.ID
}

// Open opens revisioned gadget state over a store and an assembly provider.
func Open(ctx context.Context, scope vaults.Scope, revision string, store vaults.Store, provider assembly.Provider) (*Locket, error) {
	if scope.Parent == "" || revision == "" || provider == nil {
		return nil, errors.New("gadget locket needs a gadget ID, recipe revision and provider")
	}
	v, err := vaults.Open(ctx, scope, revision, mechanism{}, store)
	if err != nil {
		return nil, err
	}
	return &Locket{handle: v, provider: provider, recipe: revision, subject: scope.Parent}, nil
}

// Vault returns the overlay handle used to read and change the gadget’s state.
func (l *Locket) Vault() *vaults.Vault { return l.handle }

// MountsAndBounds asks the assembly provider for mounts and interval bounds when the root is visible.
func (l *Locket) MountsAndBounds(ctx context.Context, t0, t1 time.Duration) (assembly.MountAndBounds, error) {
	if err := l.available(ctx); err != nil {
		return assembly.MountAndBounds{}, err
	}
	return l.provider.MountsAndBounds(t0, t1)
}

// PoseAt asks the assembly provider for the gadget pose at one scene time.
func (l *Locket) PoseAt(ctx context.Context, at time.Duration) (assembly.SolvedPose, error) {
	if err := l.available(ctx); err != nil {
		return assembly.SolvedPose{}, err
	}
	return l.provider.PoseAt(at)
}

// available checks cancellation, ownership and recipe revision before using the provider.
func (l *Locket) available(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	child, found, err := l.handle.Lookup(ctx, Key)
	if err != nil {
		return err
	}
	var recipe string
	if !found || child.State.Frame != l.subject ||
		json.Unmarshal(child.State.Value, &recipe) != nil || recipe != l.recipe {
		return errors.New("gadget locket has no mechanism for this recipe revision")
	}
	return nil
}

type mechanism struct{}

// Generate supplies the default gadget entry for an overlay with no edits.
func (mechanism) Generate(ctx context.Context, scope vaults.Scope, revision string) ([]vaults.Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	value, err := json.Marshal(revision)
	if err != nil {
		return nil, err
	}
	return []vaults.Entry{{Key: Key, State: vaults.TemporalState{Frame: scope.Parent, Value: value}}}, nil
}
