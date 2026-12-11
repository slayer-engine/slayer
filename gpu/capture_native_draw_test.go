//go:build darwin && draw

package gpu

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The bounds native capture is held to against the software walk: nearly
// every ray agrees on what it met, and where both met the same thing,
// they agree on how far and which way it faces. picked: a silhouette ray
// may fall either side of an edge between float32 walks, and a depth or
// normal agrees to the refinement both share.
const (
	captureAgreeing    = 0.995
	captureDepthApart  = 1e-4 // relative
	captureNormalApart = 1e-3 // in the normal's length
)

// captureGrid is width by height rays down the z axis over the staging
// world, from x -14 to 14 and y -3 to 3, through every thing in it, its
// edges and the space between.
func captureGrid(width, height int) []maths.Ray {
	rays := make([]maths.Ray, 0, width*height)
	for row := range height {
		for column := range width {
			x := -14 + 28*(float64(column)+0.5)/float64(width)
			y := -3 + 6*(float64(row)+0.5)/float64(height)
			rays = append(rays, maths.Ray{At: maths.V(x, y, 30), Dir: maths.V(0, 0, -1)})
		}
	}
	return rays
}

func TestNativeCaptureMeetsWhatTheSoftwareWalkMeets(t *testing.T) {
	world, _ := stagingWorld(t)
	const width, height = 224, 48
	rays := captureGrid(width, height)
	native, err := captureHits(world, 0, width, height, rays, nativeTraversal)
	if err != nil {
		t.Fatal(err)
	}
	walked, err := captureHits(world, 0, width, height, rays, softwareTraversal)
	if err != nil {
		t.Fatal(err)
	}
	agreed, surfaces, meshes := 0, 0, 0
	for index := range rays {
		one, other := native[index], walked[index]
		if one.Kind != other.Kind || one.Surface != other.Surface {
			continue
		}
		agreed++
		if one.Kind == MetNothing {
			continue
		}
		surfaces++
		if one.Kind == MetMesh {
			meshes++
		}
		if math.Abs(one.Depth-other.Depth) > captureDepthApart*other.Depth {
			t.Errorf("ray %d: depth %g natively, %g walked", index, one.Depth, other.Depth)
		}
		if one.Normal.Sub(other.Normal).Len() > captureNormalApart {
			t.Errorf("ray %d: normal %v natively, %v walked", index, one.Normal, other.Normal)
		}
	}
	if share := float64(agreed) / float64(len(rays)); share < captureAgreeing {
		t.Fatalf("native and walked capture agree on %.4f of rays, under %.3f",
			share, captureAgreeing)
	}
	// the fixture must put meshes under the rays, or the native path,
	// which only meshes take, proves nothing
	if meshes == 0 || surfaces == meshes {
		t.Fatalf("%d surface rays, %d on meshes: the fixture does not hold "+
			"meshes beside other things", surfaces, meshes)
	}
}
