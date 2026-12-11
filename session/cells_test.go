package session

import (
	"testing"

	"github.com/slayer-engine/slayer/job"
)

// TestJobCellsReachThePaint holds that a job's cut cells ask the tracer
// for a cut cast, cubes and silence do not, and any other cells are
// refused.
func TestJobCellsReachThePaint(t *testing.T) {
	for cells, want := range map[string]bool{"": false, "cubes": false, "cut": true} {
		paint, err := jobPaint(job.Painting{Extant: "voxel", Cells: cells})
		if err != nil {
			t.Fatalf("cells %q: %v", cells, err)
		}
		if paint.VoxelCut != want {
			t.Errorf("cells %q: cut %t, want %t", cells, paint.VoxelCut, want)
		}
	}
	if _, err := jobPaint(job.Painting{Extant: "voxel", Cells: "round"}); err == nil {
		t.Error("cells round was taken")
	}
}
