package session

// A terrain may lay flights of terraces on its ground, as the terrace
// package builds them. Each flight is laid on the survey before the ground
// is, so the camera and everything founded on the ground stand on its
// treads, and the drawn ground is cut for it in the pass that lays it.
//
// Its treads are drawn in their own covers, its walls are stacked with the
// strew's, and a field over it is sown along its contours.

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/scrith/elements/earth/strew"
	"github.com/slayer-engine/scrith/elements/earth/titan/terrace"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// flight is a flight of terraces as the set says it and as it was laid.
type flight struct {
	said set.Terraces
	laid terrace.Laid
}

// layTerraces lays each flight the terrain says on the survey, and says
// in the draw's notes what each laid.
func (stage *staging) layTerraces(ground set.Terrain) error {
	for _, said := range ground.Terraces() {
		laid, err := terrace.Lay(said.Flight(stage.west, stage.north),
			stage.ground, stage.lowest)
		if err != nil {
			return fmt.Errorf("the terraces %s: %w", said.Name, err)
		}
		stage.terraces = append(stage.terraces, flight{said: said,
			laid: laid})
		stage.given.cached = append(stage.given.cached, cacheNote{told: true,
			what: terraceNote(said.Name, laid)})
		for _, run := range laid.Runs {
			stage.given.cached = append(stage.given.cached, cacheNote{
				told: true, what: stage.runNote(said.Name, laid, run)})
		}
	}
	return nil
}

// runNote is what the draw's notes say of the water's run on a tread:
// where it begins and ends, [east, north], how long its channel is, and
// how far its bed falls along it.
func (stage *staging) runNote(name string, laid terrace.Laid,
	run terrace.Run) string {
	first, last := run.Line[0], run.Line[len(run.Line)-1]
	way := "off the flight"
	if run.Spouted {
		way = "through a spout"
	}
	length := 0.0
	for at := 1; at < len(run.Line); at++ {
		length += math.Hypot(run.Line[at][0]-run.Line[at-1][0],
			run.Line[at][1]-run.Line[at-1][1])
	}
	return fmt.Sprintf("the terraces %s: water on tread %d of %d from "+
		"(%.2f, %.2f) to (%.2f, %.2f) %s, %.1f m, its bed falling %.3f m",
		name, run.Tread, len(laid.Treads), first[0]+stage.west,
		stage.north-first[1], last[0]+stage.west, stage.north-last[1], way,
		length, run.Beds[0]-run.Beds[len(run.Beds)-1])
}

// the clear water a flight's channels carry, as arid's cove stages clear
// water: wholly through its surface, mirroring by Fresnel at its index,
// darkened by the way a ray takes through it
const (
	// channelThrough and channelGloss are the share let through and the
	// Fresnel mirror's scale: a clear dielectric, as the cove's. Defined.
	channelThrough, channelGloss = 1, 1
	// channelIndex is water's refractive index, the cove's 1.333.
	channelIndex = 1.333
	// channelMetres is how many metres one of the world's units is.
	// Defined: the map's metres.
	channelMetres = 1
	// channelRank is the channels' water's rank, under the nought every
	// clear thing a set says has until it says one. The tracer takes two
	// clear things of one index and rank for one medium, so a set's own
	// sea or pool of water never clashes with it; and where the two meet,
	// the set's is the water there. Defined.
	channelRank = -1
)

// channelExtinction is clear water's extinction, red, green and blue, per
// metre: scene/hanauma's clear sea water, slayer's own.
var channelExtinction = maths.RGB(.24, .034, .019)

// channelWaterLook is what a flight's channels carry: clear water, the
// cove's, darkened over the way each ray takes through it, so a few
// centimetres of it are nearly clear over the stone. It is a pane to the
// sun, as a flat sheet is, so the bed under it is lit through its top.
func channelWaterLook() (*thing.Material, error) {
	medium, err := thing.NewClearMedium("channel water", channelExtinction,
		channelMetres)
	if err != nil {
		return nil, err
	}
	return &thing.Material{Name: "channel water", Through: channelThrough,
		Gloss: channelGloss, Index: channelIndex, Rank: channelRank,
		ClearMedium: medium, Pane: true, Source: "scene/hanauma's clear " +
			"water, through arid's cove material"}, nil
}

// addWater adds each flight's water to the world: its channels' and
// spouts' linings in the stone the set says, and the clear water running
// in them and falling from the spouts.
func (stage *staging) addWater(ground set.Terrain) error {
	look, err := channelWaterLook()
	if err != nil {
		return err
	}
	for _, each := range stage.terraces {
		if each.said.Water == nil {
			continue
		}
		lining, water, err := each.laid.Watered()
		if err != nil {
			return fmt.Errorf("the terraces %s: %w", each.said.Name, err)
		}
		stage.world.Add(thing.Thing{Shape: lining,
			Material: stage.surfaceLook(ground, each.said.Water.Lining)})
		stage.world.Add(thing.Thing{Shape: water, Material: look})
	}
	return nil
}

// terraceNote is what the draw's notes say of a flight laid: its treads,
// its rise, how high its walls stand, and the earth cut and filled.
func terraceNote(name string, laid terrace.Laid) string {
	low, high := math.Inf(1), math.Inf(-1)
	for _, riser := range laid.Risers {
		low, high = min(low, riser.Drop()), max(high, riser.Drop())
	}
	return fmt.Sprintf("the terraces %s: %d treads a rise of %.2f m "+
		"apart, walls %.2f to %.2f m high; %s", name, len(laid.Treads),
		laid.Rise, low, high, marginNote(laid))
}

// marginNote is what the draw's notes say of a flight's margin and the
// earth moved: how wide the margin is, how many walls taper across it,
// how far the margin moved the treads' levels from the survey's mean to
// keep cut and fill equal, and the earth cut and filled, the margin's
// apart.
func marginNote(laid terrace.Laid) string {
	var cut, fill, marginCut, marginFill, moved float64
	for _, tread := range laid.Treads {
		cut, fill = cut+tread.Cut, fill+tread.Fill
		marginCut, marginFill = marginCut+tread.MarginCut,
			marginFill+tread.MarginFill
		moved = max(moved, math.Abs(tread.Level-tread.Mean))
	}
	return fmt.Sprintf("a margin of %.2f m, %d walls tapering across it, "+
		"levels %.3f m from the survey's mean at most; %.0f cubic metres "+
		"cut and %.0f filled, of them %.0f and %.0f in the margin",
		laid.Margin(), len(laid.Tapers), moved, cut, fill, marginCut,
		marginFill)
}

// terracedAt is the height of the made ground at a place of the scene's
// frame, x east and z south, and false where no flight's outline holds
// it: a tread's level past the margin, and in the margin the graded
// survey, where no drawn ground is laid to answer for it.
func (stage *staging) terracedAt(x, z float64) (float64, bool) {
	for _, each := range stage.terraces {
		if level, on := each.laid.Level(x, z); on {
			return level, true
		}
		if made, on := each.laid.Made(x, z); on && stage.drawn == nil {
			return made, true
		}
	}
	return 0, false
}

// terracedGround is a drawn ground with each flight cut into it.
func (stage *staging) terracedGround(built *mesh.Mesh) (*mesh.Mesh,
	error) {
	for _, each := range stage.terraces {
		var err error
		if built, err = each.laid.Cut(built); err != nil {
			return nil, fmt.Errorf("the terraces %s: %w", each.said.Name, err)
		}
	}
	return built, nil
}

// addTreads adds each flight's treads to the world and to the grounds
// things stand on: tilled where a field lies over them, and of the
// flight's soil elsewhere.
func (stage *staging) addTreads(ground set.Terrain) error {
	for _, each := range stage.terraces {
		soil, tilled, err := each.laid.Topsoil(stage.tilledOver(each.laid))
		if err != nil {
			return fmt.Errorf("the terraces %s: %w", each.said.Name, err)
		}
		stage.addTread(soil, stage.surfaceLook(ground, each.said.Soil))
		stage.addTread(tilled, stage.surfaceLook(ground, each.said.Tilled))
	}
	return nil
}

// addTread adds treads of one cover to the world and to the grounds,
// where there are any.
func (stage *staging) addTread(treads *mesh.Mesh, look *thing.Material) {
	if treads == nil {
		return
	}
	stage.world.Add(thing.Thing{Shape: treads, Material: look})
	stage.grounds = append(stage.grounds, treads)
	stage.groundExtent = union(stage.groundExtent, treads.Bounds())
}

// surfaceLook is a tread's cover as what the tread is made of: the
// surface laid everywhere, mottled as it says, as the ground's own is.
func (stage *staging) surfaceLook(ground set.Terrain,
	layer set.CoverLayer) *thing.Material {
	level, _, _ := ground.Cover()
	west, north, _, _, _ := ground.Window()
	cover := coveredGround(level, stage.lowest, []set.CoverLayer{layer},
		maths.V(west, 0, -north))
	material := &thing.Material{Name: "terrace " + layer.Name(),
		Source: layer.Source(), Colour: surfaceLight(layer), Texture: cover}
	if cover.HasRelief() {
		material.Finish = cover
	}
	return material
}

// tilledOver is the outlines of the set's fields that lie over a flight,
// in the scene's metres: those its rows, at each field's own spacing,
// fall inside.
func (stage *staging) tilledOver(laid terrace.Laid) [][][2]float64 {
	var outlines [][][2]float64
	for _, said := range stage.recipes.Fields() {
		sown := fieldOf(said, stage.west, stage.north)
		if overLines(sown.Corners, laid.Rows(sown.Rows)) {
			outlines = append(outlines, sown.Corners)
		}
	}
	return outlines
}

// terraceRows is the lines a field's rows run along on the flights it
// lies over, at its own spacing, and none where it lies over none.
func (stage *staging) terraceRows(sown cereals.Field) [][][2]float64 {
	var lines [][][2]float64
	for _, each := range stage.terraces {
		rows := each.laid.Rows(sown.Rows)
		if overLines(sown.Corners, rows) {
			lines = append(lines, rows...)
		}
	}
	return lines
}

// overLines is whether any corner of some lines lies inside an outline.
func overLines(outline [][2]float64, lines [][][2]float64) bool {
	for _, line := range lines {
		for _, point := range line {
			if cereals.Inside(outline, point[0], point[1]) {
				return true
			}
		}
	}
	return false
}

// terraceWalls are every flight's walls, as the strew stacks them, each
// named by its flight's name and its own.
func (stage *staging) terraceWalls() []strew.Wall {
	var walls []strew.Wall
	for _, each := range stage.terraces {
		for _, wall := range each.laid.Walls() {
			wall.Name = fmt.Sprintf("the terraces %s, %s", each.said.Name,
				wall.Name)
			walls = append(walls, wall)
		}
	}
	return walls
}
