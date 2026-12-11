package set

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing/fstest"
	"time"

	"github.com/janearc/gophernology"
	"github.com/janearc/gophernology/climate"
	"github.com/janearc/gophernology/season"
	"github.com/slayer-engine/manufactory/manufacture"
	yaml "gopkg.in/yaml.v3"
)

// byDate is the season a plant recipe says when its foliage is to follow
// the scene's date and place: gophernology works the leaf stage and the
// bloom from the climate normals the scene names, and drawnStages gives
// the stage drawn.
const byDate = "by-date"

// normalsKey is the scene key that names the climate normals file.
const normalsKey = "climate-normals"

// How far a normals station may be from the scene's place and still
// speak for its weather. Picked: 25 km keeps the station in the same
// weather as the place for a typical year, and 100 m of height is about
// two thirds of a degree Celsius at the standard lapse rate.
const (
	normalsDistance  = 25000 // metres from the scene's place
	normalsElevation = 100   // metres above or below it
)

// normalsName is the name the normals file is loaded under. LoadNormals
// reads the files a pattern matches in a file system, and this file is
// the only one in the one it is given.
const normalsName = "normals.csv"

// evergreenLeaves is the leaves drawn of a plant whose leaves do not
// fall, whatever its stage.
const evergreenLeaves = manufacture.LeafFull

// The bloom words of the stage table, short so its rows read across.
const (
	shut   = manufacture.BloomNone   // no flowers open, none fallen
	open   = manufacture.BloomOpen   // flowers open
	fallen = manufacture.BloomFallen // petals on the ground
)

// stageRow is one leaf stage's row of the stage table: the leaves drawn,
// and the bloom drawn of a tree that flowers, by its bloom status.
type stageRow struct {
	leaves string
	blooms map[season.BloomStatus]string
}

// drawn is a row of the stage table: the leaves drawn, then the bloom
// drawn before the tree's bloom, during it and after it.
func drawn(leaves, before, during, after string) stageRow {
	return stageRow{leaves: leaves, blooms: map[season.BloomStatus]string{
		season.PreBloom: before, season.InBloom: during,
		season.PostBloom: after}}
}

// drawnStages is the one table from gophernology's answer for a day to
// the stage the manufactory draws: a row for each known leaf stage, and
// in it the bloom of a tree that flowers by each known bloom status. A
// stage or status it has no row or column for, the unknowns, is refused.
//
// Petals lie on the ground after the bloom only while the leaves break
// or open. In full leaf they are gone, and a dormant tree after its bloom
// is the tree past its leaf fall. Authored: gophernology says when the
// bloom ends, not how long its petals lie.
var drawnStages = map[season.LeafStage]stageRow{
	season.Dormant:     drawn(manufacture.LeafDormant, shut, open, shut),
	season.BudBreaking: drawn(manufacture.LeafBudBreak, shut, open, fallen),
	season.LeafOut:     drawn(manufacture.LeafOut, shut, open, fallen),
	season.InFullLeaf:  drawn(manufacture.LeafFull, shut, open, shut),
	season.Colouring:   drawn(manufacture.LeafColouring, shut, open, shut),
	season.Falling:     drawn(manufacture.LeafFalling, shut, open, shut),
}

// phenologyOptions are given to every gophernology call after the
// climate. Nothing in the package assigns them; its tests do, to answer
// for a species of their own.
var phenologyOptions []gophernology.Option

// byDateFoliage is what a plant recipe that says season: by-date keeps:
// what the plant says of its leaves, its plant at each stage it can be
// drawn at, the bloom the recipe says, which wins over the date's, and
// the stage worked from the scene, nothing until the scene is read.
type byDateFoliage struct {
	foliage manufacture.Foliage
	plants  map[manufacture.TreeStage]manufacture.Kind
	bloom   string
	stage   manufacture.TreeStage
}

// datedRecipe is a plant recipe that says season: by-date: its name, and
// the season it says, which a refusal points at.
type datedRecipe struct {
	name string
	said *yaml.Node
}

// datedWeather is what season: by-date works a plant's foliage from: the
// scene's place and day, and the options gophernology is asked with, the
// normals among them.
type datedWeather struct {
	place   gophernology.Place
	on      gophernology.Date
	options []gophernology.Option
}

// drawnLeaves is the leaves drawn of a plant in a leaf stage. A plant
// that keeps its leaves is in full leaf whatever the stage; one whose
// leaves fall, in a stage the table has no row for, the unknown stage
// among them, has none.
func drawnLeaves(deciduous bool, stage season.LeafStage) (stageRow, bool) {
	if !deciduous {
		return drawn(evergreenLeaves, shut, shut, shut), true
	}
	named, found := drawnStages[stage]
	return named, found
}

// drawnBloom is the bloom drawn of a plant in a row of the table by its
// bloom status: none for a plant that draws no flowers, whatever the
// status; for one that does, a status the row has no column for, the
// unknown status among them, has none.
func drawnBloom(flowers bool, leaves stageRow,
	status season.BloomStatus) (string, bool) {
	if !flowers {
		return shut, true
	}
	named, found := leaves.blooms[status]
	return named, found
}

// bloomsDrawn is every bloom a plant can be drawn with: all of them for
// a plant that flowers, none for one that does not.
func bloomsDrawn(flowers bool) []string {
	if flowers {
		return manufacture.BloomStageNames()
	}
	return []string{shut}
}

// byDateOf is the by-date foliage of a plant: the plant at each stage it
// can be drawn at, to be chosen from once the scene is read, and the
// bloom its recipe says. A plant with no stages is refused, as it is at
// any one season.
func byDateOf(plant manufacture.Kind, bloom string) (*byDateFoliage,
	error) {
	foliage := manufacture.FoliageOf(plant)
	plants := map[manufacture.TreeStage]manufacture.Kind{}
	for _, leaves := range manufacture.LeafStageNames() {
		for _, flowering := range bloomsDrawn(foliage.Flowers) {
			stage := manufacture.TreeStage{Leaves: leaves, Bloom: flowering}
			staged, err := manufacture.WithStage(plant, stage)
			if err != nil {
				return nil, err
			}
			plants[stage] = staged
		}
	}
	return &byDateFoliage{foliage: foliage, plants: plants,
		bloom: bloom}, nil
}

// foliageByDate works the season of every plant recipe that says
// season: by-date, in the order the scene writes them. A scene that names
// climate normals and has no such recipe is refused: nothing reads them.
func (reading reader) foliageByDate(scene *yaml.Node) error {
	dated := reading.datedRecipes(valueNode(scene, "recipes"))
	if normals := valueNode(scene, normalsKey); len(dated) == 0 &&
		normals != nil {
		return reading.refuse(normals, "%s is the weather season: by-date "+
			"works a plant's foliage from, and no plant recipe here says "+
			"season: by-date, so nothing reads it", normalsKey)
	}
	if len(dated) == 0 {
		return nil
	}
	weather, err := reading.weatherFor(scene, dated[0])
	if err != nil {
		return err
	}
	for _, recipe := range dated {
		if err := reading.dated(recipe, weather); err != nil {
			return err
		}
	}
	return nil
}

// datedRecipes is every recipe of the scene's that says season: by-date,
// in the order written.
func (reading reader) datedRecipes(block *yaml.Node) []datedRecipe {
	var dated []datedRecipe
	if block == nil {
		return nil
	}
	for at := firstKey; at+valueAfter < len(block.Content); at += pairWidth {
		name := block.Content[at].Value
		if reading.set.recipes[name].byDate != nil {
			said := valueNode(block.Content[at+valueAfter], "season")
			dated = append(dated, datedRecipe{name: name, said: said})
		}
	}
	return dated
}

// weatherFor is what by-date needs of the scene: its date, its place and
// the climate normals it names. A scene that lacks one is refused at the
// first recipe that asks for it, naming what is missing. The place is at
// sea level: a scene on the ground says no height of its own.
func (reading reader) weatherFor(scene *yaml.Node, first datedRecipe) (
	datedWeather, error) {
	if missing := reading.lacking(scene); missing != "" {
		return datedWeather{}, reading.refuse(first.said, "plant recipe %s "+
			"says season: by-date, which works its foliage from the "+
			"scene's date, its place and the climate normals it names, "+
			"and this scene says %s", first.name, missing)
	}
	normals, err := reading.normals(valueNode(scene, normalsKey))
	if err != nil {
		return datedWeather{}, err
	}
	made := reading.set
	day := *made.when
	asked := append([]gophernology.Option{gophernology.WithClimate(normals)},
		phenologyOptions...)
	return datedWeather{place: gophernology.Place{Latitude: made.latitude,
		Longitude: made.longitude},
		on: gophernology.Date{Year: day.year, Month: time.Month(day.month),
			Day: day.of}, options: asked}, nil
}

// lacking is the first of by-date's needs the scene does not say, in the
// words a refusal uses, or nothing when it says them all.
func (reading reader) lacking(scene *yaml.Node) string {
	place := valueNode(scene, "location")
	switch {
	case reading.set.when == nil:
		return "no date"
	case !says(place, "lat") || !says(place, "lon"):
		return "no location (lat and lon)"
	case reading.set.climateNormals == "":
		return "no " + normalsKey + ": a NOAA 1991-2020 daily normals " +
			"file, relative to the set"
	}
	return ""
}

// normals loads the climate normals file the scene names. It is read as a
// profile book is, relative to the set and at most 1 MiB, and its path
// and digest join the set's sources.
func (reading reader) normals(file *yaml.Node) (*climate.Normals, error) {
	path, raw, err := reading.profileFile(reading.set.climateNormals)
	if err != nil {
		return nil, reading.refuse(file, "%s: %v", normalsKey, err)
	}
	limits := climate.Limits{Distance: normalsDistance,
		ElevationDelta: normalsElevation}
	files := fstest.MapFS{normalsName: {Data: raw}}
	loaded, err := climate.LoadNormals(files, normalsName, limits)
	if err != nil {
		return nil, reading.refuse(file, "%s %s: %v", normalsKey, path, err)
	}
	reading.set.normalsSource = &profileDependency{path: path,
		digest: sha256.Sum256(raw)}
	return loaded, nil
}

// dated works one recipe's stage from the weather and keeps its plant
// at that stage. The stage is folded into the recipe's digest, so a
// plant whose stage changed is a changed recipe.
func (reading reader) dated(recipe datedRecipe, weather datedWeather) error {
	stored := reading.set.recipes[recipe.name]
	foliage := stored.byDate.foliage
	if foliage.Species == "" {
		return reading.refuse(recipe.said, "plant recipe %s says season: "+
			"by-date, and the profile of %s names no species: give it the "+
			"binomial gophernology knows it by, as species:, or say "+
			"summer, autumn or winter", recipe.name, stored.profileSpecies)
	}
	state, err := gophernology.What(context.Background(), foliage.Species,
		weather.place, weather.on, weather.options...)
	if err != nil {
		return reading.refuse(recipe.said, "plant recipe %s says season: "+
			"by-date, and gophernology has no answer for %s at %s on %s: %v",
			recipe.name, foliage.Species, placeWords(weather.place),
			weather.on, err)
	}
	worked, refusal := stageOfState(recipe.name, stored.byDate, weather,
		state)
	if refusal != "" {
		return reading.refuse(recipe.said, "%s", refusal)
	}
	stored.byDate.stage = worked
	plant := stored.byDate.plants[worked]
	stored.profileKind = &plant
	sum := sha256.Sum256([]byte(stored.digest + " stage " + worked.Leaves +
		" " + worked.Bloom))
	stored.digest = hex.EncodeToString(sum[:])
	reading.set.recipes[recipe.name] = stored
	return nil
}

// stageOfState is the stage drawn of a by-date plant on the day
// gophernology answered for, by the table, with the bloom its recipe
// says in place of the day's. A leaf stage or, for a plant that flowers
// and says no bloom, a bloom status the table does not know is refused.
func stageOfState(recipe string, dated *byDateFoliage,
	weather datedWeather, state season.State) (manufacture.TreeStage,
	string) {
	foliage := dated.foliage
	leaves, found := drawnLeaves(foliage.Deciduous, state.Foliage.Stage)
	if !found {
		return manufacture.TreeStage{}, unknownStage(recipe,
			foliage.Species, weather, state.Foliage)
	}
	worked := manufacture.TreeStage{Leaves: leaves.leaves,
		Bloom: dated.bloom}
	if dated.bloom != "" {
		return worked, ""
	}
	worked.Bloom, found = drawnBloom(foliage.Flowers, leaves,
		state.Flowering.Status)
	if !found {
		return manufacture.TreeStage{}, unknownBloom(recipe,
			foliage.Species, weather, state.Flowering)
	}
	return worked, ""
}

// unknownStage is the refusal of a leaf stage gophernology does not
// know: the species, the day, the place, the stages it could be, and
// both ends of it, each with its day or the reason it has none.
func unknownStage(recipe, species string, weather datedWeather,
	leaves season.Foliage) string {
	return fmt.Sprintf("plant recipe %s says season: by-date, and "+
		"gophernology does not know the leaf stage of %s at %s on %s, so "+
		"no season is guessed: it could be any of %v, from %s to %s",
		recipe, species, placeWords(weather.place), weather.on,
		leaves.Possible, boundaryWords(leaves.From), boundaryWords(leaves.To))
}

// unknownBloom is the refusal of a bloom status gophernology does not
// know, for a plant that flowers: the species, the day, the place and
// both ends of the status, each with its day or the reason it has none.
func unknownBloom(recipe, species string, weather datedWeather,
	flowering season.Flowering) string {
	return fmt.Sprintf("plant recipe %s says season: by-date, and "+
		"gophernology does not know whether %s is in bloom at %s on %s, so "+
		"no bloom is guessed: from %s to %s; say bloom: to draw one",
		recipe, species, placeWords(weather.place), weather.on,
		boundaryWords(flowering.From), boundaryWords(flowering.To))
}

// placeWords is a place as the scene says it.
func placeWords(place gophernology.Place) string {
	return fmt.Sprintf("lat %g, lon %g", place.Latitude, place.Longitude)
}

// boundaryWords is one end of a leaf stage: its event and the day it
// falls on, or the reason gophernology gives for having no day.
func boundaryWords(end season.Boundary) string {
	if end.Known {
		return fmt.Sprintf("%s on %s", end.Event, end.Estimate.Day)
	}
	return fmt.Sprintf("%s, not known: %s", end.Event, end.Reason)
}
