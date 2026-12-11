package placement

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
)

// Scene updates placements and camera without rebuilding already cached meshes.
func (cache *DisplayCache) Scene(read set.Set) (*DisplayScene, error) {
	if cache == nil {
		return nil, fmt.Errorf("working display cache is unavailable")
	}
	scene, err := displayShot(read)
	if err != nil {
		return nil, err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.meshes == nil {
		cache.meshes = map[displayKey]*DisplayMesh{}
	}
	if cache.worlds == nil {
		cache.worlds = map[string]*DisplayMesh{}
	}
	for _, each := range read.Things() {
		skin, err := cache.thingMesh(read, each)
		if err != nil {
			return nil, &DisplayThingError{Thing: each.Name(), Err: err}
		}
		scene.Objects = append(scene.Objects, DisplayObject{ID: "scene.set.things/" + each.Name(), Name: each.Name(), Mesh: skin, At: SpaceAt(each)})
	}
	worldLamps := 0
	scene.WorkingSkyOmitted = read.Light() == "moon" && (read.InSpace() || stage.WorldOnly(read))
	if said, exists := read.World(); exists {
		world := thing.NewWorld()
		if err := stage.Add(world, said, maths.Vec{}); err != nil {
			return nil, err
		}
		scene.Lights = WorkingLights(world)
		worldLamps = len(world.Lamps)
		scene.VolumeBounds = WorkingVolumeBounds(world, 0)
		scene.OmittedVolumeBounds = len(world.Volumes) - len(scene.VolumeBounds)
		scene.GiantAtmospheres = WorkingGiantAtmospheres(world)
		scene.GiantBoundaries = WorkingGiantBoundaries(world, 0)
		// A scene Moon can stage its own sky or refuse an authored one.
		// Ground daylight can also take precedence over the world half.
		if read.Light() != "moon" && (read.InSpace() || stage.WorldOnly(read)) {
			scene.SkyGradient = WorkingSkyGradient(world.Sky)
		}
		scene.WorkingSkyOmitted = scene.WorkingSkyOmitted || (scene.SkyGradient == nil && world.Sky != nil)
		if len(world.Things) > 0 {
			builder := newDisplayBuilder()
			builder.localPicking = true
			checkWorldDepth := len(said.Bodies()) > 0
			origin := compactWorldOrigin(world.Things)
			for _, part := range world.Things {
				placed := *part
				if origin != (maths.Vec{}) && !part.Hidden() {
					at := part.At(0)
					at.Origin = at.Origin.Sub(origin)
					placed.Motion = thing.Still(at)
				}
				if err := builder.thing(placed); err != nil {
					return nil, err
				}
				if checkWorldDepth && !part.Hidden() && beyondDisplayFar(part.Shape.Bounds(), part.At(0), scene.Eye) {
					scene.FarClippedWorldSurfaces++
				}
			}
			skin, err := builder.finish()
			if err != nil {
				return nil, err
			}
			key, err := worldMeshKey(skin, builder.components)
			if err != nil {
				return nil, err
			}
			if kept := cache.worlds[key]; kept != nil {
				skin = kept
			} else {
				cache.worlds[key] = skin
			}
			if origin == (maths.Vec{}) {
				low, high, _ := skin.Bounds()
				scene.SplitWorldVertices = max(worldCoordinateMagnitude(low), worldCoordinateMagnitude(high)) > DisplayFar
			}
			scene.Objects = append(scene.Objects, DisplayObject{ID: "scene.world", Name: "world", Mesh: skin, At: maths.Subspace{Origin: origin}})
		}
	}
	scene.addSpaceLight(read, worldLamps)
	return scene, nil
}

// displayManufactured uses a native coarse representation, never dropped faces.
func displayManufactured(sceneSeed uint64, row manufacture.Kind, each set.Thing) (*DisplayMesh, error) {
	request := Construction{Kind: row, SceneSeed: sceneSeed, ObjectSeed: int(each.Seed()), Complexity: "hull"}
	skin, coarseError := displayConstruction(request)
	if coarseError == nil {
		return skin, nil
	}
	if each.Complexity() == "hull" {
		return nil, coarseError
	}
	request.Complexity = each.Complexity()
	skin, authoredError := displayConstruction(request)
	if authoredError != nil {
		return nil, fmt.Errorf("coarse mesh: %v; authored %s mesh: %w", coarseError, request.Complexity, authoredError)
	}
	skin.Notice = "Authored detail · coarse mesh unavailable"
	skin.Diagnostic = coarseError.Error()
	return skin, nil
}

// displayConstruction retains native validation at every representation boundary.
func displayConstruction(request Construction) (*DisplayMesh, error) {
	specimen, err := Make(request)
	if err != nil {
		return nil, err
	}
	parts, err := specimen.Things(maths.Local())
	if err != nil {
		return nil, err
	}
	builder := newDisplayBuilder()
	builder.localPicking = true
	for _, part := range parts {
		if err := builder.thing(part); err != nil {
			return nil, err
		}
	}
	return builder.finish()
}

// Pick intersects current working placements, including unselectable world blockers.
func (scene *DisplayScene) Pick(x, y float64) string {
	hit, found := scene.PickAt(x, y)
	if !found || hit.ID == "scene.world" {
		return ""
	}
	return hit.ID
}

// Drag intersects the current object's horizontal plane; captured points may leave the image.
func (scene *DisplayScene) Drag(id string, x0, y0, x1, y1 float64) (float64, float64, error) {
	if scene == nil {
		return 0, 0, fmt.Errorf("working scene is unavailable")
	}
	for _, object := range scene.Objects {
		if object.ID != id || id == "scene.world" {
			continue
		}
		return scene.DragHeight(object.At.Origin.Y, x0, y0, x1, y1)
	}
	return 0, 0, fmt.Errorf("working scene has no selected object")
}

// DragHeight intersects a checked authored object's horizontal plane.
func (scene *DisplayScene) DragHeight(height, x0, y0, x1, y1 float64) (float64, float64, error) {
	first, err := scene.displayPlane(x0, y0, height)
	if err != nil {
		return 0, 0, err
	}
	last, err := scene.displayPlane(x1, y1, height)
	if err != nil {
		return 0, 0, err
	}
	delta := last.Sub(first)
	if !displayFinite(delta.X) || !displayFinite(delta.Z) {
		return 0, 0, fmt.Errorf("working drag produced an invalid displacement")
	}
	return delta.X, -delta.Z, nil
}

// DragViewDepth moves east and north at the camera depth of an absolute
// placement. Both pointer rays meet one view-facing plane through the
// anchor, so moving across the horizon keeps the same projection. Only the
// east/north components survive: a vertical drag in a level view cannot
// change the placement, while a pitched view has a north/south component.
func (scene *DisplayScene) DragViewDepth(anchor maths.Vec, x0, y0, x1, y1 float64) (float64, float64, error) {
	// Stop extending the lens rays a full image beyond any edge. This
	// bounds captured motion without imposing a narrower field of view.
	if x1 < -1 || x1 > 2 || y1 < -1 || y1 > 2 {
		return 0, 0, fmt.Errorf("working drag is too far outside the image")
	}
	first, err := scene.displayRay(x0, y0)
	if err != nil {
		return 0, 0, err
	}
	last, err := scene.displayRay(x1, y1)
	if err != nil {
		return 0, 0, err
	}
	forward := scene.Eye.Forward()
	from, firstOK := dragViewPoint(first, anchor, forward)
	to, lastOK := dragViewPoint(last, anchor, forward)
	if !firstOK || !lastOK {
		return 0, 0, fmt.Errorf("working drag cannot reach the placement's camera depth")
	}
	delta := to.Sub(from)
	if !displayFinite(delta.X) || !displayFinite(delta.Z) {
		return 0, 0, fmt.Errorf("working drag produced an invalid displacement")
	}
	return delta.X, -delta.Z, nil
}

// dragViewPoint intersects a pointing ray with the camera-facing plane through the drag anchor.
func dragViewPoint(ray maths.Ray, anchor, forward maths.Vec) (maths.Vec, bool) {
	along := ray.Dir.Dot(forward)
	depth := anchor.Sub(ray.At).Dot(forward)
	// Reject a numerically parallel or backward ray without clipping
	// valid edge rays from the widest supported perspective lenses.
	const minimumForward = 1e-12
	if !displayFinite(along) || along < minimumForward || !displayFinite(depth) || depth <= 0 {
		return maths.Vec{}, false
	}
	return ray.Point(depth / along), true
}

// displayRay returns the eye ray through the pixel at image coordinates x and
// y, which are fractions of the image width and height. It fails for a nil
// scene, an empty image or a coordinate that is not finite.
func (scene *DisplayScene) displayRay(x, y float64) (maths.Ray, error) {
	if scene == nil || scene.Width <= 0 || scene.Height <= 0 || !displayFinite(x) || !displayFinite(y) {
		return maths.Ray{}, fmt.Errorf("working image coordinates are invalid")
	}
	// Native film.Ray works at integer pixel centres, including captured off-image pixels.
	px, py := math.Floor(x*float64(scene.Width)), math.Floor(y*float64(scene.Height))
	if math.Abs(px) > float64(math.MaxInt32) || math.Abs(py) > float64(math.MaxInt32) {
		return maths.Ray{}, fmt.Errorf("captured working coordinates exceed native raster bounds")
	}
	return film.Look(scene.Eye, scene.Lens, int(px), int(py), scene.Width, scene.Height, maths.Band{}), nil
}

// displayPlane returns the point where the eye ray through image coordinates
// x and y meets the horizontal plane at height. It fails when the ray is
// parallel to the plane or meets it behind the eye.
func (scene *DisplayScene) displayPlane(x, y, height float64) (maths.Vec, error) {
	ray, err := scene.displayRay(x, y)
	if err != nil {
		return maths.Vec{}, err
	}
	frame := maths.Subspace{Origin: maths.V(0, height, 0)}
	distance, hit := (shape.Plane{}).Hit(frame.RayIn(ray), 0, math.Inf(1))
	if !hit || !displayFinite(distance) {
		return maths.Vec{}, fmt.Errorf("working drag is parallel to or behind the object plane")
	}
	return ray.Point(distance), nil
}

// displayFinite reports whether value is neither NaN nor infinite.
func displayFinite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
