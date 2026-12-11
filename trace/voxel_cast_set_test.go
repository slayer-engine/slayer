package trace

import (
	"context"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/scrith/trace/extant"
)

// lonelyVoxset is a voxset of one voxel a metre across, which at a moment
// after nought stands three metres along x from its home.
func lonelyVoxset(t *testing.T) voxel.Set {
	t.Helper()
	g, err := voxel.New(maths.V(1, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	motion := func(home voxel.Home, at time.Duration) voxel.Pose {
		if at == 0 {
			return voxel.Pose{}
		}
		return voxel.Pose{Offset: maths.V(3, 0, 0)}
	}
	return voxel.Set{Grid: g, Motion: motion}
}

// voxelCastAt is the voxel world of a lone voxset staged at a moment.
func voxelCastAt(t *testing.T, at time.Duration) *staged {
	t.Helper()
	world := &thing.World{Things: []*thing.Thing{{Shape: lonelyVoxset(t)}}}
	scene := stage(world, at)
	paint := Paint{VoxelCell: .5, Extant: extant.Voxel}
	if err := preparePortalWorlds(context.Background(), view{world: world, at: at}, scene, paint, false); err != nil {
		t.Fatalf("a voxset under the voxel extant was refused: %v", err)
	}
	return scene.portalWorlds.voxel(0)
}

// TestTheVoxelExtantDrawsAVoxsetAsItIs holds that a voxset is not refused
// by the voxel extant, and is drawn where its motion has put it at the
// moment, not recast from its rest.
func TestTheVoxelExtantDrawsAVoxsetAsItIs(t *testing.T) {
	down := func(x float64) maths.Ray { return maths.Ray{At: maths.V(x, 0, -5), Dir: maths.ZAxis} }
	home := voxelCastAt(t, 0)
	if _, ok := home.crowd.first(down(0), 0); !ok {
		t.Error("the voxset at home was not drawn at home")
	}
	apart := voxelCastAt(t, time.Second)
	if hit, ok := apart.crowd.first(down(3), 0); !ok || hit.dist != 4.5 {
		t.Errorf("the voxset apart was not drawn where it went: %v, %t", hit.dist, ok)
	}
}

// TestTheVoxelExtantDoesNotLeaveAVoxsetAtHome is the anti-test: apart,
// nothing is drawn at the voxel's home.
func TestTheVoxelExtantDoesNotLeaveAVoxsetAtHome(t *testing.T) {
	apart := voxelCastAt(t, time.Second)
	if _, ok := apart.crowd.first(maths.Ray{At: maths.V(0, 0, -5), Dir: maths.ZAxis}, 0); ok {
		t.Error("the voxset apart was still drawn at home")
	}
}
