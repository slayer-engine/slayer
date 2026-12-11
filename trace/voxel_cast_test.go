package trace

import (
	"context"
	"image"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

func TestVoxelCastOccupancyChangesSilhouetteAndPreservesSource(t *testing.T) {
	ball := &thing.Thing{Shape: shape.Sphere{Radius: 1}}
	world := &thing.World{Things: []*thing.Thing{ball}}
	scene := stage(world, 0)
	if err := preparePortalWorlds(context.Background(), view{world: world}, scene, Paint{VoxelCell: .5, Extant: extant.Voxel}, false); err != nil {
		t.Fatal(err)
	}
	w := scene.portalWorlds
	cast := w.voxel(0)
	ray := maths.Ray{At: maths.V(.9, .49, -3), Dir: maths.ZAxis}
	if _, ok := scene.crowd.first(ray, 0); ok {
		t.Fatal("source unexpectedly hit")
	}
	hit, ok := cast.crowd.first(ray, 0)
	if !ok || hit.dist != 2.5 || hit.paintNormal(ray.Point(hit.dist)) != maths.ZAxis.Neg() || w.surfaces[hit.thing.thing] != 1 || w.cells != 64 {
		t.Fatalf("voxel hit %+v present %t cells %d", hit, ok, w.cells)
	}
	if ball != world.Things[0] || ball.Shape != (shape.Sphere{Radius: 1}) {
		t.Fatal("voxel cast mutated source")
	}
	if _, ok := cast.crowd.first(maths.Ray{At: maths.V(.9, .9, -3), Dir: maths.ZAxis}, 0); ok {
		t.Fatal("empty column hit")
	}
}
func TestVoxelCastRefusesUnsupportedAndOversizedSources(t *testing.T) {
	for _, v := range []struct {
		s shape.Shape
		c float64
	}{{shape.Plane{}, 1}, {shape.Sphere{Radius: 1}, math.SmallestNonzeroFloat64}, {shape.Sphere{Radius: 1}, math.NaN()}} {
		room := maxCastCells
		if _, err := castSolid(context.Background(), v.s, v.c, &room); err == nil {
			t.Fatalf("cast %T at %v", v.s, v.c)
		}
	}
}
func TestVoxelCastPhysicalPortalChangesOnlyTheTransmittedSilhouette(t *testing.T) {
	ball := portalBall(maths.V(0, 0, -4), maths.RGB(0, 1, 0))
	ball.Shape = shape.Sphere{Radius: 1}
	world := &thing.World{Things: []*thing.Thing{portalPane(), ball}}
	kind := extant.Voxel
	config := Paint{Portals: []Portal{{Surface: 1, Front: Crossing{Extant: &kind}}}, VoxelCell: .5}
	req := PaintRequest{World: world, Eye: maths.Subspace{Origin: maths.V(.9, .49, 0)}, Size: image.Pt(1, 1), RaysPerSide: 1}
	f, err := RenderPaint(t.Context(), req, config)
	if err != nil || f.At(0, 0).Light() != maths.RGB(0, 1, 0) {
		t.Fatalf("cast pixel %v, %v", f, err)
	}
	f, err = RenderPaint(t.Context(), req, Paint{})
	if err != nil || f.At(0, 0).Light() != (maths.Light{}) {
		t.Fatalf("source pixel %v, %v", f, err)
	}
}
func TestVoxelCastThinTriangleIsNotItsBoundingBox(t *testing.T) {
	tri, err := shape.NewMesh([]maths.Vec{maths.V(2, 0, -3), maths.V(4, 0, -3), maths.V(2, 2, -3)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	room := maxCastCells
	s, err := castSolid(t.Context(), tri, .25, &room)
	if err != nil {
		t.Fatal(err)
	}
	v := s.(voxelSolid)
	for _, r := range []struct {
		xy  maths.Vec
		hit bool
	}{{maths.V(2.1, .1, 0), true}, {maths.V(3.9, 1.9, 0), false}} {
		d, ok := v.Hit(maths.Ray{At: r.xy, Dir: maths.ZAxis.Neg()}, 0, 100)
		if ok != r.hit || ok && d != 2.875 {
			t.Fatalf("ray %v sees %v at %v", r.xy, ok, d)
		}
	}
}
func BenchmarkPortalMomentStaging(b *testing.B) {
	for _, tc := range []struct {
		name   string
		offset time.Duration
	}{{"base", 0}, {"offset", time.Second}} {
		b.Run(tc.name, func(b *testing.B) {
			offset := tc.offset
			world := &thing.World{Things: []*thing.Thing{portalPane(), portalBall(maths.V(0, 0, -3), maths.Grey(1))}}
			config := Paint{Portals: []Portal{{Surface: 1, Front: Crossing{Moment: &offset}, Back: Crossing{Moment: &offset}}}}
			b.ReportAllocs()
			for b.Loop() {
				s := stage(world, 0)
				if err := preparePortalWorlds(context.Background(), view{world: world}, s, config, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
