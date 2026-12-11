package session

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/slayer/set"
)

func TestVoxelResolutionFollowsTheNamedCamera(t *testing.T) {
	dir := t.TempDir()
	spec := `
dims: [20, 20, 21]
palette: {1: [230, 65, 30]}
ops:
  - fill: {capsule: {from: [10, 10, 3], to: [10, 10, 18], radius: 3}, paint: 1}
`
	if err := os.WriteFile(filepath.Join(dir, "post.yaml"), []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	scene := `
"$schema": https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: voxel detail
  setting: space
  light: none
  world:
    materials:
      paint: {colour: {srgb_linear: [0.5, 0.5, 0.5]}, source: eye}
    voxels:
      post:
        spec: post.yaml
        at: [0, 0, 0.42]
        size: {value: 0.04, unit: m}
        material: paint
        mesh: true
        detail:
          - {pixels: 0, size: {value: 0.08, unit: m}}
          - {pixels: 200, size: {value: 0.005, unit: m}}
        source: eye
  film: {width: 600, height: 600, wide: 58}
  cameras:
    far:
      location: {at: [0, -30, 1]}
      orientation: {look_at: [0, 0, 0.4]}
    near:
      location: {at: [0, -1.6, 0.7]}
      orientation: {look_at: [0, 0, 0.4]}
`
	file := filepath.Join(dir, "scene.yaml")
	read, err := set.Read(file, []byte(scene))
	if err != nil {
		t.Fatal(err)
	}
	faces := func(camera string, pixels int) (int, float64) {
		t.Helper()
		drawn := stagedWorld(read, asked{set: file, camera: camera, width: pixels, height: pixels})
		if drawn.err != nil {
			t.Fatal(drawn.err)
		}
		if len(drawn.world.Things) != 1 {
			t.Fatalf("%s camera placed %d shapes", camera, len(drawn.world.Things))
		}
		post := drawn.world.Things[0]
		mesh, ok := post.Shape.(*shape.MeshGroup)
		if !ok {
			t.Fatalf("%s camera staged %T", camera, post.Shape)
		}
		floor := mesh.Bounds().Min.Y + post.At(0).Origin.Y
		return mesh.FaceCount(), floor
	}
	far, farFloor := faces("far", 600)
	near, nearFloor := faces("near", 600)
	preview, _ := faces("near", 96)
	if far >= near || far != preview {
		t.Errorf("face counts: far %d, near %d, near preview %d", far, near, preview)
	}
	if math.Abs(farFloor) > 1e-10 || math.Abs(nearFloor) > 1e-10 {
		t.Errorf("sampled floor moved: far %g, near %g", farFloor, nearFloor)
	}
}
