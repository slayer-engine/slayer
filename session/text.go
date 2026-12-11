package session

import (
	"fmt"
	"path/filepath"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

// letters stands a text's letters on the ground where the set says, its
// baseline so far above it, facing its bearing and turning as it says,
// each letter a thing in the text's colour.
func (stage *staging) letters(each set.Text) error {
	east, north, up := each.At()
	place, err := stage.at(east, north)
	if err != nil {
		return err
	}
	place.Y += up
	return stage.lettersAt(each, place, 1)
}

// flatLetters uses mean-ground elevation zero for text in a space set.
func (stage *staging) flatLetters(read set.Set, unit float64) error {
	for _, each := range read.Texts() {
		east, north, up := each.At()
		place := maths.V(east, up, -north).Scale(1 / unit).Add(stage.worldShift)
		if err := stage.lettersAt(each, place, unit); err != nil {
			return fmt.Errorf("text %q: %w", each.Name(), err)
		}
	}
	return nil
}

// lettersAt places a text object and records its scene position.
func (stage *staging) lettersAt(each set.Text, place maths.Vec, unit float64) error {
	stage.places[each.Name()] = place
	stage.note(each.Name(), "text", place)
	text := textOf(each, place, filepath.Dir(stage.given.set))
	text.Size /= unit
	text.Depth /= unit
	text.Bevel /= unit
	text.VoxelPitch /= unit
	tally, err := text.Staged(stage.world)
	if err != nil {
		return err
	}
	stage.made.things += tally.Things
	stage.made.faces += tally.Faces
	stage.made.kept += tally.Kept
	return nil
}

// textOf is the manufactory's text of what the set says of one: its
// words in its font, found from dir, the set file's own directory, when
// the font is a file, standing at a place.
func textOf(each set.Text, place maths.Vec, dir string) manufacture.Text {
	size, depth, bevel, smooth, tolerance := each.Measures()
	red, green, blue, gloss := each.Colour()
	bearing, spin := each.Facing()
	return manufacture.Text{Name: each.Name(), Words: each.Words(),
		Font: each.Font(), Dir: dir, Size: size, Depth: depth,
		Bevel: bevel, Smooth: smooth * maths.Degree, Tolerance: tolerance,
		Colour: maths.RGB(red, green, blue), Gloss: gloss, At: place,
		Bearing: bearing, Spin: spin, VoxelPitch: each.VoxelPitch()}
}
