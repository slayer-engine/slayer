package trace

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// meet is how far along a ray, between near and far, it first meets this
// thing, in the world's own distances.
func (placed *placedThing) meet(ray maths.Ray, near,
	far float64) (float64, bool) {
	local := placed.at.RayIn(ray)
	nearLocal, farLocal := near/placed.scale, far/placed.scale
	solid := placed.solid()
	var reached float64
	var ok bool
	if hitter, exact := solid.(shape.Hitter); exact {
		reached, ok = hitter.Hit(local, nearLocal, farLocal)
	} else {
		reached, ok = march(solid, local, nearLocal, farLocal)
	}
	along := reached * placed.scale
	return along, ok
}

// landing is where on a mesh of slayer's a ray landed, when it met one:
// which face, and where on it, so its normal needs no search.
type landing struct {
	met     mesh.Met
	meshed  bool
	normal  maths.Vec
	grouped bool
}

// reach is meet, and where the ray landed when the thing is slayer's
// mesh: the same distance, worked the same way, so a search by reach
// finds what a search by meet finds.
func (placed *placedThing) reach(ray maths.Ray, near,
	far float64) (float64, landing, bool) {
	if group, ok := placed.thing.Shape.(*shape.MeshGroup); ok {
		local := placed.at.RayIn(ray)
		distance, normal, hit := group.HitNormal(local, near/placed.scale, far/placed.scale)
		return distance * placed.scale, landing{normal: normal, grouped: hit}, hit
	}
	skin, isMesh := placed.thing.Shape.(*mesh.Mesh)
	if !isMesh {
		along, ok := placed.meet(ray, near, far)
		return along, landing{}, ok
	}
	local := placed.at.RayIn(ray)
	met, ok := skin.Meet(local, near/placed.scale, far/placed.scale)
	return met.Along() * placed.scale, landing{met: met, meshed: ok}, ok
}

// march steps along the ray by the distance to the nearest surface
// until it is close enough to count, and is a miss if it leaves the
// shape's box or takes marchSteps steps without arriving.
//
// A step that long cannot pass through the surface if the shape's
// Distance is a true distance; a shape that says more than the truth
// can be stepped over.
//
// Close enough is touch's share of the shape's reach, or of the
// point's distance from the origin where that is more, so a shape with
// no edge is measured where the march is.
func march(solid shape.Shape, ray maths.Ray, near,
	far float64) (float64, bool) {
	box := solid.Bounds()
	enter, leave, ok := box.Hit(ray, near, far)
	if !ok {
		return 0, false
	}
	size := marchReach(box)
	along := enter
	for i := 0; i < marchSteps && along <= leave; i++ {
		at := ray.Point(along)
		gap := solid.Distance(at)
		if math.Abs(gap) < touched(size, at.Len()) {
			return along, true
		}
		along += math.Abs(gap)
	}
	return 0, false
}

// hit is a ray meeting a thing: the thing, placed, how far along the
// ray it is, in the world's distances, and where it landed on a mesh.
type hit struct {
	thing placedThing
	dist  float64
	on    landing
}

// normal is the way the thing faces where the ray met it, turned
// against the ray: for slayer's mesh, what meshNormal says, and for
// any other shape, the shape asked at the point.
func (met hit) normal(point, dir maths.Vec) maths.Vec {
	if met.on.grouped {
		return met.thing.toward(met.on.normal, dir)
	}
	skin, isMesh := met.thing.thing.Shape.(*mesh.Mesh)
	if !isMesh || !met.on.meshed {
		return met.thing.facing(point, dir)
	}
	return met.meshNormal(skin, dir)
}

// meshNormal is the way a mesh faces where the ray met it, turned against
// the ray, as for any shape.
//
// Where the mesh is shaded smooth and the eye sees
// the front of the face by the winding of its corners, but that normal lies
// under the face, as the ground's does at a ridge where a survey with four
// metres between samples gives corners the slope of the ridge's other flank,
// it is the same normal turned the other way, over the face, and leaned back
// along the face's way by the least that makes it face the eye.
func (met hit) meshNormal(skin *mesh.Mesh, dir maths.Vec) maths.Vec {
	_, flat := met.sides(skin)
	turned := met.thing.toward(skin.NormalAt(met.on.met), dir)
	if !skin.Smooth() || flat.Dot(dir) >= 0 || turned.Dot(flat) >= 0 {
		return turned
	}
	side := turned.Neg()
	seen := -flat.Dot(dir.Unit())
	if !(seen > 0) {
		return flat
	}
	share := (leastFacing + side.Dot(dir.Unit())) / seen
	return side.Add(flat.Scale(share)).Unit()
}

// opposed is whether a mesh is shaded smooth, the eye sees the front of the
// face the ray met, by the winding of its corners, and the smooth normal
// points away from the face by more than leastOpposed names: it is then the
// normal of another surface than the face's.
func opposed(skin *mesh.Mesh, smooth, flat, dir maths.Vec) bool {
	return skin.Smooth() && flat.Dot(dir) < 0 &&
		smooth.Dot(flat) < -leastOpposed
}

// sides are the two ways a mesh faces where a ray met it, in the world: the
// smooth normal its corners blend to, and the flat face's own, on whichever of
// its two sides the winding of its corners gives.
func (met hit) sides(skin *mesh.Mesh) (smooth, flat maths.Vec) {
	turn := met.thing.at.Orientation
	smooth = turn.Out(skin.NormalAt(met.on.met)).Unit()
	one, two, three := skin.Corners(met.on.met.Face())
	flat = turn.Out(two.Sub(one).Cross(three.Sub(one))).Unit()
	return smooth, flat
}

// boundaryNormal keeps the side of a clear HeightField boundary tied to its
// bilinear geometry even when its spectral shading normal points elsewhere.
// Other shapes retain their established normal behavior.
func (met hit) boundaryNormal(point, dir maths.Vec) maths.Vec {
	material := met.thing.thing.Material
	if material != nil && material.Through > 0 {
		if _, hasGeometryNormal :=
			met.thing.solid().(shape.GeometricNormaler); hasGeometryNormal {
			local := met.thing.at.In(point)
			return met.thing.toward(shape.GeometricNormal(
				met.thing.solid(), local), dir)
		}
	}
	return met.normal(point, dir)
}

// face is the face's own way out where the ray met it, turned to the
// side normal is on: for slayer's mesh shaded smooth, the flat face its
// corners' normals bend. Anywhere else there is no face apart from the
// normal, and it is normal itself. Where meshNormal has turned the normal
// over to the eye's side of the face, it is on the face's own side.
func (met hit) face(normal maths.Vec) maths.Vec {
	skin, isMesh := met.thing.thing.Shape.(*mesh.Mesh)
	if !isMesh || !met.on.meshed || met.on.grouped || !skin.Smooth() {
		return normal
	}
	one, two, three := skin.Corners(met.on.met.Face())
	return met.thing.toward(two.Sub(one).Cross(three.Sub(one)),
		normal.Neg())
}

// lifted is the point the ray met, raised on slayer's mesh shaded smooth to
// the curved surface its normals draw, so a light grazing it is not cut
// into teeth by the faces beside it; anywhere else, the point itself. The
// light is asked from it by raised, unless raised says otherwise.
func (met hit) lifted(point maths.Vec) maths.Vec {
	skin, isMesh := met.thing.thing.Shape.(*mesh.Mesh)
	if !isMesh || !met.on.meshed {
		return point
	}
	at := met.thing.at
	return at.Out(skin.Lifted(met.on.met, at.In(point)))
}

// raised is where the lamps and the sky are asked from at a point the ray
// met: lifted, except on a smooth mesh where the smooth normal is opposed to
// the face the eye sees. There the corners' tangent planes lie across the
// face, and raising the point to them puts it under the face, where every ray
// is shut out; the point is asked from as it is.
func (met hit) raised(point, dir maths.Vec) maths.Vec {
	skin, isMesh := met.thing.thing.Shape.(*mesh.Mesh)
	if !isMesh || !met.on.meshed {
		return met.lifted(point)
	}
	smooth, flat := met.sides(skin)
	if opposed(skin, smooth, flat, dir) {
		return point
	}
	return met.lifted(point)
}

// look is one ray asked of the world, and what travels with it: the ray, how
// wide the pixel asking is, in radians, so a surface knows how much of itself
// is being asked for, zero for a lone ray, and how many mirrors the ray has
// come off already.
//
// come is how far the look had come before its ray began, where nothing else
// accounts for that way: the earlier steps of a march through a field. A
// surface is that much further from the eye than it is along the ray, for the
// detail it is asked at and the haze over it.
type look struct {
	ray   maths.Ray
	pixel float64
	// shifted is whether the look has a fine pixel of its own, at
	// across and down, whose MarchShift sets where its march takes its
	// samples in each step; a look without one takes the middle.
	shifted      bool
	across, down uint32
	// seed is the finished pixel's own number, which its rays share, and
	// part which of its parts rays this ray is: each takes its own part
	// of every look at the sky, turned by the seed (gathering)
	seed        uint32
	part, parts int
	// diffused is how many times the look has left a matte surface to
	// gather the light round it: nought for the eye's own and a mirror's
	diffused int
	// grain is the angular width of a pixel of the finished picture,
	// which pixel's rays share: a wrinkle fades by it
	grain  float64
	bounce int
	come   float64
	// onward is whether the ray is a later leg of the look, off a
	// mirror or out of a field's march, and so not the eye's own
	onward bool
	// crossed is how many clear surfaces the look has bent through, and
	// slipped how many it has passed that were no boundary at all.
	//
	// inside is the clear media the look is in, in the order it
	// entered them, and holding how many of them there are: what a clear
	// surface has on each side of it is worked out from these. A medium
	// is an index and rank, optionally with a named optical identity: two
	// sheets of one glass are its way in and its way out.
	crossed int
	slipped int
	inside  [mostHeld]held
	holding int
	// lastClearTIR records whether the most recent clear-boundary event
	// reflected at the critical angle. It follows later mirror legs so
	// medium-sample diagnostics can distinguish reflection from transmission.
	lastClearTIR bool
	// oceanEvents counts every followed reflection or transmission at the
	// explicitly tagged ocean, independently on each copied ray branch.
	oceanEvents int
	// discless is whether the ray leaves the sun's disc out of the sky it
	// finds, because the surface it left shows the lamps' highlight, which
	// is that sun's light already. It holds for that sky, and through the
	// clear surfaces on the way to it, and for no opaque or mirrored one.
	//
	// Limit: on rough water whose faces are of another width than the
	// highlight's lobe it is not set, and the sun is counted twice. Only
	// the tagged sea passes a mirrored look through a clear surface, so
	// the flag it carries through one is live there and nowhere else.
	discless bool
	state    *rayState
	// paint is the look's paint selection, held by value so a paint
	// render allocates per frame and not per sample; it is read only
	// where made is set.
	paint paintSelection
}

// held is a clear medium a look is inside: its index, and its rank among
// clear things that overlap. Things of one index and one rank are one
// medium: the two faces of a pane or of a layer of water, each a sheet
// and a thing of its own, are the way into and the way out of the same
// glass or the same water.
type held struct {
	index       float64
	rank        int
	clearMedium *thing.ClearMedium
}

// same reports whether two held media have the same index and rank, and the
// same named medium.
func (one held) same(other held) bool {
	if one.index != other.index || one.rank != other.rank {
		return false
	}
	// Unnamed media retain the historical index/rank identity. Named
	// media also require their stable optical ID to match.
	return one.clearMedium.Name() == other.clearMedium.Name()
}

// of is the medium a clear material is.
func of(material *thing.Material) held {
	return held{index: material.Dense(), rank: material.Rank,
		clearMedium: material.ClearMedium}
}

const (
	// mostHeld is how many clear media a look can be inside at once.
	// Picked: twice what it can bend through, for the media it enters
	// without bending.
	mostHeld = 2 * refractions
	// slips is how many clear surfaces that are no boundary a look may
	// pass straight through. Picked: twice what it can bend through; a
	// glass of water wants two, one into the water inside the glass's
	// wall and one out of it.
	slips = 2 * refractions
	// air is the index of what a look is in when it is in no clear thing.
	air = 1.0
)

// in is whether the look is inside a clear medium.
func (seen look) in(one held) bool {
	for _, each := range seen.inside[:seen.holding] {
		if each.same(one) {
			return true
		}
	}
	return false
}

// medium is what the look is in, and whether that is anything but the
// air: of the clear media it is inside, the one of the highest rank, and
// among equals the one it entered last. Inside none it is in the air.
func (seen look) medium() (held, bool) {
	in := held{index: air}
	for at, each := range seen.inside[:seen.holding] {
		if at == 0 || each.rank >= in.rank {
			in = each
		}
	}
	return in, seen.holding > 0
}

// without is the look no longer inside a medium, the rest in their
// order. It leaves it once: a look that entered the same medium twice,
// through two things of it, is still inside it once.
func (seen look) without(one held) look {
	kept, left := 0, false
	for _, each := range seen.inside[:seen.holding] {
		if !each.same(one) || left {
			seen.inside[kept] = each
			kept++
			continue
		}
		left = true
	}
	for at := kept; at < seen.holding; at++ {
		seen.inside[at] = held{}
	}
	seen.holding = kept
	return seen
}

// boundary is what a clear surface is to a look that meets it.
//
// relative is the index of what the light goes into over the index of
// what it comes from, which is all Snell and Fresnel ask. real is whether
// the surface is a boundary at all: it is not when the thing the look
// enters is outranked by one it is already in, nor when the thing it
// leaves was not the medium it was in, and then the light goes straight
// on, with nothing mirrored and nothing bent.
//
// entering is whether the
// look is going into the thing or coming out of it.
//
// With one clear thing in the air this is what the tracer always did:
// its index going in and the inverse coming out.
type boundary struct {
	relative float64
	real     bool
	entering bool
}

// meets is the boundary a clear surface of a thing is to the look.
func (seen look) meets(material *thing.Material) boundary {
	one := of(material)
	before, some := seen.medium()
	if seen.in(one) {
		after, _ := seen.without(one).medium()
		return boundary{relative: after.index / before.index,
			real: before.same(one)}
	}
	if some && one.rank < before.rank {
		// outranked by what the look is already in: no boundary
		return boundary{relative: 1, entering: true}
	}
	return boundary{relative: one.index / before.index, real: true,
		entering: true}
}

// follows is whether the look can go on past a clear surface: a true
// boundary costs one of its bends, a surface that is none one of its slips, and
// a thing it enters must have room among the things it is inside.
func (seen look) follows(at boundary) bool {
	if at.entering && seen.holding >= mostHeld {
		return false
	}
	if at.real {
		return seen.crossed < refractions
	}
	return seen.slipped < slips
}

// along is the same look down another ray, having come so far: a
// segment of a bent march, or the way out of a field.
func (seen look) along(ray maths.Ray, come float64) look {
	seen.ray, seen.come, seen.onward = ray, come, true
	return seen
}

// mirrored is the look off a mirror, down the mirrored ray: one bounce
// more. It has come no way that is not accounted for, since the
// mirror's own surface is hazed over the way to it.
func (seen look) mirrored(ray maths.Ray) look {
	seen.ray, seen.come, seen.onward = ray, 0, true
	seen.bounce++
	return seen
}

// passed is the look through a clear surface of a thing, down the ray it
// leaves by: inside the thing now if it was not, and out of it if it
// was; one bend more when the surface was a boundary, one slip more when
// it was not.
func (seen look) passed(ray maths.Ray, material *thing.Material,
	at boundary) look {
	seen.ray, seen.come, seen.onward = ray, 0, true
	seen.lastClearTIR = false
	if at.real {
		seen.crossed++
	} else {
		seen.slipped++
	}
	if !at.entering {
		return seen.without(of(material))
	}
	seen.inside[seen.holding] = of(material)
	seen.holding++
	return seen
}

// turnedBack is the look a clear surface reflected whole, past the
// critical angle: one bend more, and inside whatever it was inside.
func (seen look) turnedBack(ray maths.Ray) look {
	seen.ray, seen.come, seen.onward = ray, 0, true
	seen.crossed++
	seen.lastClearTIR = true
	return seen
}

// shade is what one look brings back: the first thing its ray meets,
// lit by every lamp that can see that point, or the sky, with whatever
// volumes lie in front of it added over.
func shade(scene *staged, seen look) frame.Pixel {
	if scene.portalWorlds != nil {
		scene = scene.portalWorlds.scene(seen.state)
	}
	ray := seen.ray
	told := scene.walked
	if told != nil {
		// the steps of a mirror's look are told at its depth
		before := told.bounce
		told.bounce = seen.bounce
		defer func() { told.bounce = before }()
	}
	var drawn frame.Pixel
	var distance float64
	if into, enters := entering(scene.fields, ray); enters {
		// a surface before the field is the picture as usual
		met, found := scene.crowd.first(ray, 0)
		if !found || met.dist > into.dist {
			if told != nil {
				told.tell("the ray enters a field", "at",
					into.dist)
			}
			return bent(scene, seen, into)
		}
		distance = met.dist
		drawn = surfaceAt(scene, seen, met)
	} else {
		drawn, distance = surface(scene, &seen)
	}
	if len(scene.volumes) == 0 {
		if seen.holding == 0 {
			return drawn
		}
		return clearMediumSegment(scene, seen, drawn, ray, distance)
	}
	water := activeClearMedium(seen)
	mixedClearCloud := water != nil && clearCloudVolumes(scene.volumes)
	var gathered passage
	if mixedClearCloud {
		gathered = throughClear(scene, seen, distance, water)
	} else {
		gathered = throughShifted(scene, ray, float64(drawn.Depth),
			scene.shiftFor(seen))
	}
	if told != nil {
		told.tell("the volumes along the ray", "keep", gathered.keep,
			"add", gathered.added)
	}
	if gathered == untouched() {
		return drawn
	}
	light := drawn.Light().Times(gathered.keep).Add(gathered.added)
	open := (1 - float64(drawn.Cover)) * most(gathered.keep)
	pixel := pixelOf(light, float32(1-open), drawn.Depth)
	if mixedClearCloud {
		return pixel
	}
	return attenuateClearSegment(pixel, water, ray, distance)
}

// clearCloudVolumes reports whether there is at least one volume and every
// volume is a clear-cloud overlay.
func clearCloudVolumes(volumes []placedVolume) bool {
	if len(volumes) == 0 {
		return false
	}
	for index := range volumes {
		if _, ok := volumes[index].med.(interface{ ClearMediumOverlay() }); !ok {
			return false
		}
	}
	return true
}

// surface is what one ray brings back from the surfaces alone: the first
// thing it meets, lit by every lamp that can see that point through the
// volumes in the way, or the sky.
func surface(scene *staged, seen *look) (frame.Pixel, float64) {
	ray := seen.ray
	met, found := scene.crowd.first(ray, 0)
	if scene.lampStates != nil && scene.prepared != nil && scene.lampStates.geometry {
		if cast, changed, voxel, ok := scene.lampVoxel(*seen, met, found); ok {
			return surfaceReady(cast, changed, voxel), voxel.dist
		}
	}
	return surfaceHit(scene, *seen, met, found)
}

// surfaceHit is the pixel and distance for a look once its nearest thing
// is known. A look that met nothing gets the sky, with the sun's disc
// unless the look leaves it out, and an infinite distance. A look that met
// a thing gets that thing's surface and its distance.
func surfaceHit(scene *staged, seen look, met hit, found bool) (frame.Pixel, float64) {
	ray := seen.ray
	if !found {
		endless := math.Inf(1)
		beyond := scene.skyAt(ray.Dir)
		// and the sun, where it is drawn as a disc and the ray finds it
		disc := film.Discs(scene.discs, ray.Dir)
		if !seen.discless && disc != (maths.Light{}) {
			beyond = beyond.Add(disc)
		}
		sky := scene.air(ray.Dir, endless, beyond)
		if told := scene.walked; told != nil {
			told.tell("the ray meets nothing, so the sky", "along",
				ray.Dir, "light", sky)
		}
		pixel := pixelOf(sky, 0, float32(endless))
		if scene.prepared != nil {
			pixel = scene.prepared.after(seen, met, false, Ink{}, pixel)
		}
		return pixel, endless
	}
	return surfaceAt(scene, seen, met), met.dist
}

// activeClearMedium returns the clear medium the look is inside. It returns
// nil when the look is in no medium, or the medium does not exist.
func activeClearMedium(seen look) *thing.ClearMedium {
	if seen.holding == 0 {
		return nil
	}
	active, exists := seen.medium()
	if !exists {
		return nil
	}
	return active.clearMedium
}

// named is what a look met, for a replay to say: its material, its
// shape, and for slayer's mesh the face.
func (met hit) named() string {
	said := fmt.Sprintf("%T", met.thing.thing.Shape)
	if material := met.thing.thing.Material; material != nil &&
		material.Name != "" {
		said = material.Name + " " + said
	}
	if met.on.meshed {
		said += fmt.Sprintf(" face %d", met.on.met.Face())
	}
	return said
}

// surfaceAt is surface for a look already known to meet a thing.
func surfaceAt(scene *staged, seen look, met hit) frame.Pixel {
	if scene.lampStates != nil && scene.prepared != nil &&
		!scene.lampStates.settled(seen) {
		seen = scene.lampAt(seen, met)
	}
	return surfaceReady(scene, seen, met)
}

// surfaceColour is the colour shading uses at a hit: the material's
// colour, or the texture painted on it, read at the chart point for the
// footprint, and for a texture that paints by facing, the face's way and
// the ray's. Shading and capture both call it, so the two cannot drift.
func surfaceColour(material *thing.Material, paint texture.Texture,
	chart, point, faced maths.Vec, ray maths.Ray, footprint float64) maths.Light {
	colour := material.Colour
	if paint != nil {
		if oriented, has := paint.(texture.OrientedFootprinted); has {
			incidence := math.Abs(faced.Dot(ray.Dir))
			width := footprint / max(.35, incidence)
			colour = oriented.FacingWithin(chart, point, faced, width)
		} else if oriented, has := paint.(texture.Oriented); has {
			colour = oriented.Facing(chart, point, faced)
		} else {
			colour = texture.Sample(paint, chart, footprint)
		}
	}
	return colour
}

// ground is what capture knows of the place a look met a surface, before
// any colour or light: the point, the pixel's width there, the shading
// normal and the face's own way, and the point a texture is read at.
//
// It mirrors the opening of surfaceReady, which keeps its own copy so
// that shading pays for no call. The footprint test in
// paint_reflectance_test.go holds the two together.
type ground struct {
	point, local, chart maths.Vec
	normal, side, faced maths.Vec
	away, footprint     float64
	lost                float64
	material            *thing.Material
}

// groundOf is the ground of a hit seen by a look, as surfaceReady works
// it out; only capture calls it. The material is grey
// where the thing has none, and the chart is the rest point of a skinned
// mesh where a texture or finish reads one, and the local point
// otherwise.
func groundOf(seen look, met hit) ground {
	ray, placed := seen.ray, met.thing
	var g ground
	g.point = ray.Point(met.dist)
	g.local = placed.at.In(g.point)
	// how far the point is from the eye: along this ray, and whatever
	// way the look had come before it
	g.away = seen.come + met.dist
	// the pixel's width where it lands, in the thing's own units
	g.footprint = g.away * seen.pixel / placed.scale
	g.normal, g.side, g.lost = met.shadingNormal(ray, g.point, g.footprint)
	// the face's own way, before a wrinkle tilts it, for a texture that
	// paints by which way the surface faces
	g.faced = g.normal
	g.material = placed.thing.Material
	if g.material == nil {
		g.material = grey
	}
	g.chart = g.local
	if placed.paint != nil || g.material.Finish != nil {
		g.chart = met.paintPoint(g.local)
	}
	return g
}

// surfaceReady lights the surface a look met, after any lamp has been
// applied to the look by surfaceAt. A fibre surface is drawn as fibre and
// passed through the prepared paint. Any other is shaded by its material,
// with the sun's disc carried on as the look had it.
func surfaceReady(scene *staged, seen look, met hit) frame.Pixel {
	ray, placed, dist := seen.ray, met.thing, met.dist
	if material := placed.thing.Material; material != nil && material.Fibre != nil {
		pixel := fibreSurface(scene, seen, met, material.Fibre)
		if scene.prepared != nil {
			pixel = scene.prepared.fibre(scene, seen, met, pixel)
		}
		return pixel
	}
	// a ray that leaves the sun's disc out leaves it out for the sky, and
	// for what a clear surface lets through to it: whatever an opaque
	// surface sends on, or a surface mirrors, finds the disc as usual
	carried := seen.discless
	seen.discless = false
	point := ray.Point(dist)
	local := placed.at.In(point)
	// how far the point is from the eye: along this ray, and whatever
	// way the look had come before it
	away := seen.come + dist
	// the pixel's width where it lands, in the thing's own units
	footprint := away * seen.pixel / placed.scale
	normal, side, lost := met.shadingNormal(ray, point, footprint)
	// the face's own way, before a wrinkle tilts it, for a texture that
	// paints by which way the surface faces
	faced := normal
	material := placed.thing.Material
	if material == nil {
		material = grey
	}
	// a wrinkled surface's face tilts from place to place
	if material.Crinkle != nil {
		// fine wrinkles fade with the finished pixel's width in metres
		// where it lands, so a far wall is flat and not glitter
		normal = material.Crinkle.CrinkledWithin(point, normal,
			ray.Dir.Neg(), (seen.come+dist)*seen.grain)
	}
	chart := local
	if placed.paint != nil || material.Finish != nil {
		chart = met.paintPoint(local)
	}
	satin := material.Satin
	if material.Finish != nil {
		// Filter relief against the finished pixel, as with Crinkle.
		finishWidth := away * max(seen.grain, seen.pixel) / placed.scale
		normal, satin = met.surfaceFinish(material.Finish, chart, normal, ray.Dir, finishWidth)
	}
	// Optics follow the final shading normal, crinkle included: for water
	// and a clear height field, their waves' own slope fronted to the
	// side the ray met them on (shadingNormal). That side alone says
	// where a mirrored or bent look starts and which face it keeps above.
	opticalNormal := normal
	if side == (maths.Vec{}) {
		side = opticalNormal
	}
	colour := surfaceColour(material, placed.paint, chart, point, faced,
		ray, footprint)
	var glaze hitPaint
	if scene.prepared != nil && seen.state != nil && seen.state.stacked > 0 {
		glaze = scene.prepared.deposit(seen, met, colour, colour, normal)
		colour, normal = glaze.colour, glaze.normal
	}
	told := scene.walked
	if told != nil {
		told.tell("the ray meets a thing", "what", met.named(),
			"along", dist, "point", point, "normal", normal,
			"colour", colour)
	}
	emitted := emits(material, placed.shine, local, footprint)
	if material != nil {
		// a shining surface darkens toward its edge as a glowing one does
		limbShare := thing.LimbShare(material.Limb, normal, ray.Dir.Neg())
		emitted = emitted.Scale(limbShare)
	}
	lifted := met.raised(point, ray.Dir)
	if glaze.height > 0 {
		lifted = lifted.Add(normal.Scale(glaze.height))
	}
	if scene.oceanSunActive(seen, placed.thing) {
		lifted = scene.oceanWaterSide(point, lifted)
	}
	if material != nil && material.DirectSun != nil {
		var passed maths.Light
		if material.DirectSunSize > 0 {
			ways := placed.directSunWays
			for _, way := range ways {
				transmitted := scene.transmit(lifted, way, math.Inf(1))
				passed = passed.Add(transmitted)
			}
			samples := float64(len(ways))
			passed = passed.Scale(1 / samples)
		} else {
			passed = scene.transmit(lifted, *material.DirectSun, math.Inf(1))
		}
		fill := material.DirectSunFill
		masked := passed.Scale(1 - fill)
		illumination := masked.Add(maths.Grey(fill))
		emitted = emitted.Times(illumination)
	}
	lit := scene.oceanLamplight(lifted, normal, colour, seen, placed.thing)
	if material.Sheeted() {
		// paper lit from behind: its lamps' light through it (sheet.go)
		lit = lit.Add(scene.sheetBacklight(point, normal, material.Sheet,
			placed.thing))
	}
	diffused, dermalShare := met.subsurfaceAt(ray)
	scatters := dermalShare != (maths.Light{})
	thin := material.ThinTissue.Enabled() && seen.holding == 0
	// a replay tells the sky's share, so it asks for it here. A picture
	// asks only where the surface keeps its own colour, below: sixteen
	// rays cast for light that is multiplied by zero are not cast. The
	// subsurface mixture needs the local sky term before applying its share.
	var skylit maths.Light
	skyAsked := told != nil || scatters || thin
	// the sky's looks are turned by this ray's own seed, and gather the
	// light off other surfaces while it has a bounce left
	gathers := scene.gatheringOf(seen)
	if skyAsked {
		skylit = scene.skylightBy(lifted, normal, colour, gathers)
	}
	sum := emitted.Add(lit).Add(skylit)
	var scattered maths.Light
	if scatters || thin {
		local := lit.Add(skylit)
		if scatters {
			scattered = colour.Times(diffused)
			localShare := maths.RGB(1-dermalShare.R, 1-dermalShare.G, 1-dermalShare.B)
			local = local.Times(localShare)
			sum = emitted.Add(local).Add(scattered)
		}
		if thin {
			retained := 1 - material.ThinTissue.Share()
			surfaceLight := local.Add(scattered).Scale(retained)
			sum = emitted.Add(surfaceLight)
		}
	}
	if told != nil {
		told.tell("its own light, the lamps' and the sky's", "emits",
			emitted, "lamps", lit, "sky", skylit, "sum", sum)
		if scatters {
			told.tell("diffuse light through the surface", "share",
				dermalShare, "diffused", scattered)
		}
	}
	// a glossy surface mirrors whatever the eye would see along the
	// mirrored ray, once, by the share fresnel gives at this look. a
	// clear one bends what lies along the refracted ray in by snell's
	// law: fresnel's share mirrors first, Through says how much of the
	// rest passes, and whatever neither takes lights as the surface
	// itself.
	//
	// a clear surface's share is the unpolarised fresnel reflectance
	// between the air and the thing, by the side the ray arrives from.
	// past the critical angle the bend is a reflection and all of the
	// light reflects: total internal reflection. off a look's first
	// surface the mirror carries it; on a bent leg the bend does, whole.
	//
	// the two stay inside what the kernel can unroll, but for two: a
	// mirrored look does not bend, a bent look does not mirror again at
	// a clear surface, and a look bends through at most refractions
	// surfaces. there are two exceptions, both this tracer's only.
	//
	// an opaque mirror met after a bend is followed, and the kernel drops
	// it: the two pictures differ. and the tagged sea passes a mirrored
	// look through a clear surface, its event budget counting and the
	// bounce count ignored: that is CPU only, and the kernel refuses a
	// world with interface events (gpu/scene.go), so no picture differs.
	//
	// so a partial reflection of a clear surface on an already bent look
	// is paid and not followed: the light is taken from what passes and
	// nothing carries it back. a surface that is not clear keeps its
	// mirror on a bent look, as on any.
	//
	// a water ball in a surround of luminance one reads 0.98 head on
	// and 0.76 at 85 degrees of incidence, near the rim, where whole
	// light would read one; see TestAWaterBallInASurround.
	//
	// a look starts in the air unless its render was given the clear
	// media the camera is inside (the WithInitialMedia forms); nothing
	// is inferred from where the camera is, so a camera inside water
	// that was not given is drawn as if it were in the air.
	//
	// a clear surface that reflects all of what arrives, past the
	// budget or off a mirrored look, has nothing to follow it and
	// lights as the opaque surface it is.
	//
	// each colour has its own share, which only a metal makes differ: a
	// metal's comes from its complex index, a clear surface's is
	// fresnel's, the same in all three.
	//
	// a clear thing may stand inside another, water in a glass: what a
	// surface has on each side of it is then not the air and the thing,
	// and the look's boundary says what it is. where the thing entered
	// is outranked by one the look is already in, or the thing left was
	// not what the look was in, the surface is no boundary: nothing
	// mirrors and nothing bends, and the light goes straight on.
	reflects := material.Reflects(-opticalNormal.Dot(ray.Dir))
	var at boundary
	if material.Through > 0 {
		at = seen.meets(material)
	}
	if material.Through > 0 && material.Metal == nil {
		reflects = maths.Light{}
		if at.real {
			incidence := -opticalNormal.Dot(ray.Dir)
			reflects = maths.Grey(material.SplitsBetween(incidence, at.relative))
		}
	}
	// rough water mirrors by many small faces, and by their share
	rough, roughly := met.facets(material, ray, point, opticalNormal, lost,
		at)
	// a surface that shows the lamps' highlight shows the sun in it, so
	// the sky its mirror finds has no disc to show it twice. Rough
	// water's faces drop the disc only where the highlight's lobe is as
	// wide as the faces' slopes. Where the two widths differ the disc is
	// kept, and the faces and the highlight both count the sun.
	glossed := material
	if satin >= 0 && satin <= 1 && satin != material.Satin {
		finished := *material
		finished.Satin = satin
		glossed = &finished
	}
	glossed = roughened(glossed, lost)
	highlit := seen
	highlit.discless = glints(glossed) && (!roughly ||
		glossed.SlopeVariance == met.facetVariance(lost))
	lets := carried && material.Through > 0
	if roughly {
		reflects = maths.Grey(facetShare(rough))
	}
	tissueMirror := reflects.R
	share := math.Max(reflects.R, math.Max(reflects.G, reflects.B))
	through := math.Min(math.Max(material.Through, 0), 1)
	oceanBudget := scene.oceanEventBudget(placed.thing)
	oceanPolicy := oceanBudget > 0 && material.Through > 0
	follows := seen.bounce == 0 && seen.follows(at)
	if oceanPolicy {
		follows = seen.oceanEvents < oceanBudget &&
			(!at.entering || seen.holding < mostHeld)
	}
	var bent maths.Vec
	var total bool
	if through > 0 && follows {
		bent = ray.Dir
		if at.real {
			bent, total = refracted(ray.Dir, opticalNormal, at.relative)
		}
		if total {
			normalComponent := 2 * ray.Dir.Dot(opticalNormal)
			bent = ray.Dir.Sub(opticalNormal.Scale(normalComponent)).Unit()
			share, reflects = 1, maths.Grey(1)
		}
	} else if !oceanPolicy {
		through = 0
		// a clear surface that reflects all of what arrives, where
		// nothing can follow it, lights as the opaque surface it is
		if material.Through > 0 && share >= 1 {
			share, reflects = 0, maths.Light{}
		}
	}
	// an unfollowed mirror keeps the surface whole, as it always has;
	// on a bent leg fresnel's share of a clear surface is a toll light
	// pays and does not come back, which is why two panes dim twice.
	// Water past the last bounce mirrors the sky instead (lastMirror).
	tolled := seen.crossed > 0 && material.Through > 0
	var skyward maths.Light
	if !oceanPolicy && share > 0 && !tolled && seen.bounce >= bounces {
		skyward = scene.lastMirror(met, ray.Dir, opticalNormal, reflects)
		if roughly {
			skyward = scene.roughSky(ray.Dir, rough)
		}
		share, reflects = 0, maths.Light{}
	}
	follow := share > 0 && !tolled
	if oceanPolicy {
		follow = share > 0 && follows
	}
	if share > 0 || through > 0 {
		// each colour keeps what it does not mirror and does not let
		// through: none of it, for a mirror of all that arrives or a
		// pane that passes all of it; for all but a metal, the same
		// product in all three
		left := maths.RGB((1-reflects.R)*(1-through),
			(1-reflects.G)*(1-through), (1-reflects.B)*(1-through))
		if !skyAsked && left != (maths.Light{}) {
			sum = sum.Add(scene.skylightBy(lifted, normal, colour,
				gathers))
		}
		kept := sum.Times(left)
		if material.IndependentEmission {
			// The ordinary surface mixture has already retained left of the
			// emission. Add the remainder once, without changing transport.
			emissionShare := maths.RGB(1-left.R, 1-left.G, 1-left.B)
			kept = kept.Add(emitted.Times(emissionShare))
		}
		if follow && roughly {
			kept = kept.Add(scene.roughMirror(highlit, met, ray, point, side,
				rough))
		} else if follow {
			departure := scene.bounced(ray, point, opticalNormal,
				met.face(side))
			departure.At = scene.interfaceOrigin(placed, point, side,
				ray.At)
			reflected := highlit.mirrored(departure)
			if oceanPolicy {
				reflected.oceanEvents++
			}
			if total {
				reflected.lastClearTIR = true
			}
			off := shade(scene, reflected)
			kept = kept.Add(off.Light().Times(reflects))
			if told != nil {
				told.tell("a mirror, by fresnel's share", "share",
					reflects, "brought", off.Light())
			}
		}
		// total internal reflection is the mirror's where the mirror is
		// followed, and the bend's own, whole, where it is not
		passes := maths.RGB((1-reflects.R)*through,
			(1-reflects.G)*through, (1-reflects.B)*through)
		if total {
			passes = maths.Grey(1)
			if follow {
				passes = maths.Light{}
			}
		}
		if oceanPolicy && !follows {
			passes = maths.Light{}
		}
		if passes != (maths.Light{}) {
			// a reflected bend stays on the ray's side of the
			// surface, and inside whatever it was inside
			beyondSide := side.Scale(-1)
			if total {
				beyondSide = side
			}
			enter := maths.Ray{At: scene.interfaceOrigin(placed, point,
				beyondSide, ray.At), Dir: bent}
			beyond := seen.passed(enter, material, at)
			if total {
				beyond = seen.turnedBack(enter)
			}
			beyond.discless = lets
			if oceanPolicy {
				beyond.oceanEvents++
			}
			if !total && scene.portalWorlds != nil {
				beyond = scene.crossPortal(seen, met, beyond)
			}
			past := shade(scene, beyond)
			kept = kept.Add(past.Light().Times(passes))
			if told != nil {
				told.tell("a clear surface, bent by snell", "through",
					passes, "brought", past.Light())
			}
		}
		sum = kept
	} else if !skyAsked {
		sum = sum.Add(scene.skylightBy(lifted, normal, colour, gathers))
	}
	// the lamps' highlights, over what it keeps, mirrors and passes
	sum = sum.Add(skyward)
	if thin {
		transmitted := scene.thinTissueLight(met, seen, tissueMirror)
		sum = sum.Add(transmitted)
		if told != nil {
			told.tell("diffuse light across the tissue", "transmitted", transmitted)
		}
	}
	// the slope the pixel cannot show widens the highlight's lobe; a
	// bounce's leg leaves the highlights out (bounce.go)
	if glints(glossed) && seen.diffused == 0 {
		glint := scene.oceanGlint(lifted, normal, ray.Dir.Neg(), glossed,
			seen, placed.thing)
		sum = sum.Add(glint)
		if told != nil {
			told.tell("the lamps' highlights", "glint", glint)
		}
	}
	if foam := material.WakeFoam; foam != nil && throughFoam(material, at) {
		coverage := foam.At(local, scene.seconds)
		if coverage > 0 {
			opaque := *material
			opaque.WakeFoam, opaque.Through = nil, 0
			opaque.Colour, opaque.Satin = foam.Reflectance, foam.Satin
			light := scene.oceanLamplight(lifted, normal, opaque.Colour,
				seen, placed.thing).Add(scene.skylightBy(lifted, normal,
				opaque.Colour, gathers))
			if glints(&opaque) {
				towardEye := ray.Dir.Neg()
				glint := scene.oceanGlint(lifted, normal, towardEye, &opaque, seen, placed.thing)
				light = light.Add(glint)
			}
			sum = sum.Scale(1 - coverage).Add(light.Scale(coverage))
		}
	}
	if throughFoam(material, at) {
		sum = scene.surfFoam(sum, local, lifted, normal, seen, placed.thing)
	}
	if scene.prepared != nil && scene.prepared.needsPost(seen, glaze.glow) {
		sum = scene.prepared.afterLight(seen, met, true, glaze.glow, sum, 1, float32(dist))
	}
	hazed := scene.air(ray.Dir, away, sum)
	return pixelOf(hazed, 1, float32(dist))
}

// paintPoint is the point a texture is read at: the mesh's rest point where
// the hit is on a mesh that has one, and the local point otherwise.
func (met hit) paintPoint(local maths.Vec) maths.Vec {
	if met.on.meshed {
		skin := met.thing.thing.Shape.(*mesh.Mesh)
		if rest, found := skin.RestPointAt(met.on.met); found {
			return rest
		}
	}
	return local
}

// surfaceFinish carries the chart's slope with the posed surface. The
// oblique footprint approximates the wider axis of the pixel on the skin.
func (met hit) surfaceFinish(finish texture.Finish, chart, normal, dir maths.Vec,
	footprint float64,
) (maths.Vec, float64) {
	footprint /= max(.35, -normal.Dot(dir))
	slope, satin := finish.FinishAt(chart, footprint)
	if slope == (maths.Vec{}) {
		return normal, satin
	}
	if met.on.meshed {
		skin := met.thing.thing.Shape.(*mesh.Mesh)
		slope = skin.PosedSlope(met.on.met, slope)
	}
	slope = met.thing.at.Orientation.Out(slope)
	upSlope := normal.Dot(slope)
	tangent := slope.Sub(normal.Scale(upSlope))
	tilted := normal.Sub(tangent).Unit()
	if tilted.Dot(dir) < -leastFacing {
		return tilted, satin
	}
	return normal, satin
}

// throughFoam limits the mixture to real clear boundaries. The clear branch
// keeps its original IOR, initial medium and TIR state; its complete response
// is weighted by the uncovered fraction before combining opaque foam light.
func throughFoam(material *thing.Material, at boundary) bool {
	return material.Through > 0 && material.Metal == nil && at.real
}

// lamplight is what the lamps light a point of a surface with: the
// surface's colour there times each lamp's light, by how squarely the
// lamp lands on it and how much of the lamp gets there, each lamp the
// point asks counted as many times over as asked says.
//
// A lamp that lights from everywhere has already weighed itself for
// the surface.
func (scene *staged) lamplight(point, normal maths.Vec,
	colour maths.Light) maths.Light {
	return scene.lamplightExcept(point, normal, colour, -1)
}

// lamplightExcept is lamplight without the lamp at index skip.
func (scene *staged) lamplightExcept(point, normal maths.Vec,
	colour maths.Light, skip int) maths.Light {
	var sum maths.Light
	told := scene.walked
	squarely := func(toward maths.Vec, light maths.Light) float64 {
		return light.Luminance() * math.Max(0, normal.Dot(toward))
	}
	// every lamp's ray starts from the same place: the lift is a walk
	// of the marched things, made once a surface, at the first lamp that
	// needs it and not before
	var from maths.Vec
	var started bool
	var room [lampsEvery]lit
	for _, one := range scene.askedExcept(room[:], point, normal,
		squarely, skip) {
		i, toward, far := one.index, one.toward, one.far
		light := one.light.Scale(one.counts)
		if one.ambient() {
			sum = sum.Add(colour.Times(light))
			if told != nil {
				told.tell("a lamp lighting from everywhere",
					"lamp", i, "light", light)
			}
			continue
		}
		// one facing the lamp, zero edge-on, less than zero turned
		// away; and a lamp that sends nothing here needs no march
		square := normal.Dot(toward)
		if square <= 0 || light == (maths.Light{}) {
			if told != nil {
				told.tell("a lamp that does not light it",
					"lamp", i, "square", square,
					"light", light)
			}
			continue
		}
		if !started {
			from, started = scene.lifted(point, normal), true
		}
		reached := scene.unhidden(i, from, toward, far)
		// a matte surface sends what lands on it out every way alike:
		// its radiance is its colour over pi times the irradiance
		matte := colour.Times(light).Scale(square / math.Pi)
		sum = sum.Add(matte.Times(reached))
		if told != nil {
			told.tell("a lamp", "lamp", i, "toward", toward,
				"far", far, "light", light, "square", square,
				"reached", reached)
		}
	}
	return sum
}

// glint is the highlights a surface's lamps leave on it, seen along
// look: for each lamp that reaches it, the microfacet lobe of a surface
// as rough as its Satin, by the share of each colour it mirrors at the
// way half between the lamp and the eye.
//
// Not the surface's colour: a highlight is the lamp's own light, tinted
// only by what the surface mirrors, so gold's is gold and gloss paint's
// is white. Lamps that light from everywhere leave none.
func (scene *staged) glint(point, normal, look maths.Vec,
	material *thing.Material) maths.Light {
	return scene.glintExcept(point, normal, look, material, -1)
}

// glintExcept is glint without the lamp at index skip.
func (scene *staged) glintExcept(point, normal, look maths.Vec,
	material *thing.Material, skip int) maths.Light {
	viewed := normal.Dot(look)
	if !glints(material) || !(viewed > 0) {
		return maths.Light{}
	}
	var sum maths.Light
	squarely := func(toward maths.Vec, light maths.Light) float64 {
		return light.Luminance() * math.Max(0, normal.Dot(toward))
	}
	// every lamp's ray starts from the same place, lifted once a surface
	// at the first lamp that needs it
	var from maths.Vec
	var started bool
	var room [lampsEvery]lit
	for _, one := range scene.askedExcept(room[:], point, normal,
		squarely, skip) {
		light := one.light.Scale(one.counts)
		square := normal.Dot(one.toward)
		if one.ambient() || square <= 0 || light == (maths.Light{}) {
			continue
		}
		half := one.toward.Add(look).Unit()
		lobe := highlight(material, normal.Dot(half), square, viewed)
		if !(lobe > 0) {
			continue
		}
		if !started {
			from, started = scene.lifted(point, normal), true
		}
		reached := scene.unhidden(one.index, from, one.toward, one.far)
		mirrored := material.Reflects(half.Dot(look))
		sum = sum.Add(light.Times(reached).Times(mirrored).Scale(lobe))
	}
	return sum
}

// glints is whether a material leaves the lamps' highlights on it: a
// Satin or a slope variance above nought.
func glints(material *thing.Material) bool {
	return material.Satin > 0 || material.SlopeVariance > 0
}

// highlight is a material's highlight lobe at the cosines facing, lit
// and viewed: Beckmann's for its slope variance where it has one, and
// otherwise GGX's, as wide as its Satin, at most one, squared.
func highlight(material *thing.Material, facing, lit,
	viewed float64) float64 {
	if material.SlopeVariance > 0 {
		return thing.Beckmann(facing, lit, viewed, material.SlopeVariance)
	}
	satin := math.Min(material.Satin, 1)
	return thing.Microfacet(facing, lit, viewed, satin*satin)
}

// unhidden is how much of lamp i's light gets from a point to it along
// toward, through whatever stands between: and for a sun drawn as a
// disc, the share of its disc unhidden, sought along the ways across it
// its Spread gives, so its shadows soften by its width.
func (scene *staged) unhidden(i int, from, toward maths.Vec,
	far float64) maths.Light {
	if sun, ok := scene.lamps[i].(film.Sun); ok && sun.Disc && sun.Size > 0 {
		ways := sun.Spread()
		var sum maths.Light
		for _, way := range ways {
			sum = sum.Add(scene.transmit(from, way, far))
		}
		return sum.Scale(1 / float64(len(ways)))
	}
	return scene.transmit(from, toward, far)
}

// refracted is the way a clear surface bends an arriving ray, by
// snell's law. relative is the index of what the ray goes into over the
// index of what it comes from: a thing's index going into it from the
// air, the inverse coming back out, and for water against glass the one
// over the other.
//
// The normal faces the ray, as slayer's normals do. A
// ray too oblique to pass into something less dense does not bend at
// all: total internal reflection, and the caller mirrors it.
func refracted(dir, normal maths.Vec,
	relative float64) (bent maths.Vec, total bool) {
	ratio := 1 / relative
	cosine := -normal.Dot(dir)
	squared := ratio * ratio * (1 - cosine*cosine)
	if squared >= 1 {
		return maths.Vec{}, true
	}
	along := ratio*cosine - math.Sqrt(1-squared)
	return dir.Scale(ratio).Add(normal.Scale(along)).Unit(), false
}

// bounced is the ray a mirror at a point sends an arriving ray off
// along: turned about the normal, kept above the face it leaves, and
// lifted off the surface so it does not meet the point it left.
func (scene *staged) bounced(ray maths.Ray, point, normal,
	face maths.Vec) maths.Ray {
	way := ray.Dir.Sub(normal.Scale(2 * ray.Dir.Dot(normal))).Unit()
	return maths.Ray{At: scene.liftedAlong(point, normal, ray.At),
		Dir: keptAbove(way, face)}
}

// keptAbove is a mirrored way kept on the open side of the face it leaves.
// A smooth face's normal is not its own: where the eye grazes it, the
// way turned about that normal can point into the face, and would meet
// it at once. Such a way is turned back about the face's own plane, as
// far above it as it was below. A way above the face is as it was, so
// the two agree where the way lies along the face.
func keptAbove(way, face maths.Vec) maths.Vec {
	under := way.Dot(face)
	if under >= faceLevel {
		return way
	}
	return way.Sub(face.Scale(2 * under)).Unit()
}

// faceLevel is the reach of a way along a face's normal that lies in it.
const faceLevel = 0 // defined: neither above nor below

// skyAt is the sky's light from the direction toward, or no light
// with no sky.
func (scene *staged) skyAt(toward maths.Vec) maths.Light {
	if scene.sky == nil {
		return maths.Light{}
	}
	return scene.sky.Light(toward.Unit())
}

// air is light that has come dist through the haze toward the eye,
// along the ray's own direction: some of it, and the rest the haze's
// own colour, or the sky's that way.
func (scene *staged) air(along maths.Vec, dist float64,
	light maths.Light) maths.Light {
	if scene.haze.Density <= 0 {
		return light
	}
	haze := scene.haze.Colour
	if scene.haze.FromSky {
		haze = scene.skyAt(along)
	}
	kept := math.Exp(-scene.haze.Density * dist)
	hazed := light.Scale(kept).Add(haze.Scale(1 - kept))
	if told := scene.walked; told != nil {
		told.tell("the haze", "through", dist, "kept", kept, "haze",
			haze, "light", hazed)
	}
	return hazed
}

// interfaceOrigin preserves ordinary lifts while preventing an exact ocean
// departure from crossing a neighboring bilinear crease.
// A sea (clearedWater) is left by at least its clearance, so the look
// begins on the side it leaves toward and does not meet the same surface
// again within the search's touch.
func (scene *staged) interfaceOrigin(placed placedThing, point, side, from maths.Vec) maths.Vec {
	origin := scene.liftedAlong(point, side, from)
	if sea, cleared := placed.thing.Shape.(clearedWater); cleared {
		liftDistance := origin.Sub(point).Len()
		clearance := max(liftDistance, sea.Clearance()*placed.scale)
		return point.Add(side.Unit().Scale(clearance))
	}
	water, ok := placed.thing.Shape.(*arid.InfiniteMeanContinuation)
	if !ok {
		return origin
	}
	local := placed.at.In(point)
	direction := placed.at.In(origin).Sub(local)
	return placed.at.Out(water.OffsetToSide(local, direction))
}
