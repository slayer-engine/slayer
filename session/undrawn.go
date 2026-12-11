package session

import (
	"fmt"
	"os"

	"github.com/slayer-engine/slayer/set"
)

// drawnFeatures are the features of a set that names schema version 2 that
// a stage draws, by the dotted name the reader gives each. Until a stage
// draws one, a set that holds it is refused. A stage that comes to draw a
// feature adds its name here in the same change.
//
// The stage for a scene in space (afloat.go) draws its setting, and a
// still reads a film's frames a second and has no use for them.
//
// The kinds the stage builds from a thing's own keys (cosmic.go) are drawn
// by the kind the reader names, with the keys they take; the other kinds
// of version 2 are refused by name.
var drawnFeatures = map[string]bool{"scene.setting": true, "film.fps": true,
	"thing.place": true, "thing.radius": true, "thing.surface": true,
	"thing.swarm": true, "thing.turning": true}

// kindFeature is the dotted name of a thing's kind, which the reader keeps
// for each kind of version 2.
const kindFeature = "thing.kind"

// flatAirFeature is the dotted name of a layer's extent. Over a globe it is
// not drawn; over no terrain and no globe it is flat air, which flat_air.go
// draws.
const flatAirFeature = "atmosphere.extent"

// refuseUndrawn is the refusal of a set that holds a feature of schema
// version 2 that the reader keeps and no stage draws, or nil when it holds
// none. It names the first such feature in the file: the file, the line and
// column of the key, the feature, and what the key says, if it says a word
// or a number.
func refuseUndrawn(read set.Set, file string, drawn map[string]bool) error {
	flat := len(read.FlatAir()) > nothing
	for _, each := range read.Undrawn() {
		_, built := cosmicKinds[each.Says()]
		if drawn[each.Feature()] || flat && each.Feature() == flatAirFeature ||
			built && each.Feature() == kindFeature {
			continue
		}
		said := ""
		if each.Says() != "" {
			said = ": " + each.Says()
		}
		return fmt.Errorf("%s:%d:%d: %s%s is read and not yet drawn", file,
			each.Line(), each.Column(), each.Feature(), said)
	}
	return nil
}

// readDrawable is the set a file holds, read, or the refusal of a file the reader
// will not take or that holds a feature of schema version 2 that no stage
// draws.
func readDrawable(path string) (set.Set, error) {
	written, err := os.ReadFile(path)
	if err != nil {
		return set.Set{}, err
	}
	read, err := set.Read(path, written)
	if err == nil {
		err = refuseUndrawn(read, path, drawnFeatures)
	}
	return read, err
}

// readSet stages the bytes frozen by the job, or the ordinary file path when
// the job has no imported geometry. Both forms retain all undrawn refusals.
func (given asked) readSet() (set.Set, error) {
	if given.preparedSet == nil {
		return readDrawable(given.set)
	}
	read := *given.preparedSet
	return read, refuseUndrawn(read, given.set, drawnFeatures)
}
