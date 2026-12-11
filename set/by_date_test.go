package set

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/janearc/gophernology"
	"github.com/janearc/gophernology/season"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// reaganNormals is the climate normals of Washington Reagan National
// Airport, copied from gophernology's own test data; see
// testdata/climate/SOURCES.md.
const reaganNormals = "testdata/climate/normals-USW00013743.csv"

// reaganPlace is the station's own place, as a scene says it.
const reaganPlace = "  location: {lat: 38.8483, lon: -77.0342}\n"

// sacramentoPlace is a place far past any normals station's 25 km from
// Reagan National: Sacramento, California.
const sacramentoPlace = "  location: {lat: 38.5816, lon: -121.4944}\n"

// The warmth, in degree days above 0 °C summed from 1 January, at which
// each event of the made-up oak falls. On Reagan National's normals they
// come on 12 March, 23 March, 29 April, about 30 September, about 24
// October and about 18 November.
const (
	budSum       = 300
	firstLeafSum = 400
	fullLeafSum  = 900
	colourSum    = 4600
	leafFallSum  = 5000
	bareSum      = 5300
)

// madeUpFit is a thermal time fit for tests that holds everywhere: the
// event falls on the first day the warmth above 0 °C, summed from 1
// January, reaches sum.
func madeUpFit(sum float64) gophernology.Fitted {
	const (
		pole, meridian = 90, 180
		deepest        = -1000 // metres; below any dry ground
		highest        = 9000  // metres; above any mountain
	)
	return gophernology.Fitted{Model: "ThermalTime",
		Parameters: map[string]float64{"t1": 1, "T": 0, "F": sum},
		Range: gophernology.Range{South: -pole, North: pole,
			West: -meridian, East: meridian, Low: deepest, High: highest},
		Studies: 1, Cites: []string{"a made-up fit for tests"}}
}

// madeUpOak is a valley oak with a made-up fit for every foliage event,
// named as the built-in valley oak's profile names its species, so the
// test answers for it in place of the catalogue.
func madeUpOak() gophernology.Species {
	return gophernology.Species{Name: "Quercus lobata", Common: "valley oak",
		Events: map[season.Event]gophernology.Fitted{
			season.BudBreak:  madeUpFit(budSum),
			season.FirstLeaf: madeUpFit(firstLeafSum),
			season.FullLeaf:  madeUpFit(fullLeafSum),
			season.Colour:    madeUpFit(colourSum),
			season.LeafFall:  madeUpFit(leafFallSum),
			season.Bare:      madeUpFit(bareSum)}}
}

// answering has gophernology answer with these options for the rest of
// the test, and as it does by itself after it.
func answering(t *testing.T, options ...gophernology.Option) {
	t.Helper()
	phenologyOptions = options
	t.Cleanup(func() { phenologyOptions = nil })
}

// dayLine is the scene's date.
func dayLine(day string) string { return "  date: \"" + day + "\"\n" }

// normalsLine names Reagan National's normals by their whole path, so a
// set in any folder finds them.
func normalsLine(t *testing.T) string {
	t.Helper()
	path, err := filepath.Abs(reaganNormals)
	if err != nil {
		t.Fatal(err)
	}
	return "  climate-normals: " + strconv.Quote(path) + "\n"
}

// registryBook is no book: the oak is the registry's, which builds it.
const registryBook = ""

// oakRecipe is a recipe of the valley oak from a book, or from the
// registry where it is given none, at a season.
func oakRecipe(name, book, said string) string {
	where := "file: " + strconv.Quote(book)
	if book == registryBook {
		where = "family: seasonal"
	}
	return "    " + name + ": {plant: {" + where +
		", species: valley-oak}, season: " + said + "}\n"
}

// datedScene is a ground set at noon, five hours behind UTC, lit by the
// sun, with the lines given under scene and the recipes under recipes.
func datedScene(lines []string, recipes ...string) []byte {
	return sunText("sun", "  timeofday: 1200\n"+
		"  utc-offset: {value: -5, unit: h}\n"+strings.Join(lines, "")+
		"  recipes:\n"+strings.Join(recipes, ""))
}

// datedOak is the built-in valley oak by date at Reagan National.
func datedOak(t *testing.T, day string) []byte {
	t.Helper()
	return datedScene([]string{reaganPlace, dayLine(day), normalsLine(t)},
		oakRecipe("oak", registryBook, byDate))
}

// workedLeaves reads a set and gives the leaf stage its recipe of the
// name was worked to.
func workedLeaves(t *testing.T, text []byte, name string) string {
	t.Helper()
	return workedStage(t, text, name).Leaves
}

// hullDigest is the digest of a recipe's plant made as a hull from seed
// one: its crown as one box, in its season's colours, or none in winter.
func hullDigest(t *testing.T, row manufacture.Kind) string {
	t.Helper()
	made, err := manufacture.MakeWithComplexity(row, manufacture.Sow(1),
		"hull")
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Subspace{})
	if err != nil {
		t.Fatal(err)
	}
	return manufacture.Digest(things, nil)
}

// builtinOak is the built-in valley oak at a season.
func builtinOak(t *testing.T, said string) manufacture.Kind {
	t.Helper()
	name, raw, err := manufacture.EmbeddedPlantBook("seasonal")
	if err != nil {
		t.Fatal(err)
	}
	book, err := manufacture.ReadPlantBook("seasonal", name, raw)
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.New(manufacture.PlantOptions{Species: "valley-oak",
		Season: &said})
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// constructed is a recipe's plant as a set built it.
func constructed(t *testing.T, made Set, name string) manufacture.Kind {
	t.Helper()
	recipe, found := made.Recipe(name)
	if !found {
		t.Fatalf("no recipe %s", name)
	}
	row, err := recipe.Construction()
	if err != nil {
		t.Fatal(err)
	}
	return *row
}

// By date, the made-up oak at Reagan National follows its year: bare in
// January, in bud in mid March, opening in April, full in July,
// colouring in early October and falling in early November.
func TestByDateFollowsTheYearAtReagan(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	for day, want := range map[string]string{
		"2026-01-15": manufacture.LeafDormant,
		"2026-03-18": manufacture.LeafBudBreak,
		"2026-04-10": manufacture.LeafOut,
		"2026-07-15": manufacture.LeafFull,
		"2026-10-10": manufacture.LeafColouring,
		"2026-11-05": manufacture.LeafFalling,
	} {
		if got := workedLeaves(t, datedOak(t, day), "oak"); got != want {
			t.Errorf("%s: by date is %s, want %s", day, got, want)
		}
	}
}

// A plant by date is the plant of the season worked: in January the
// valley oak is made as the winter oak is, leafless, and not as the
// summer oak is. The normals join the set's sources.
func TestByDateMakesThePlantOfItsSeason(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	made, err := Read("t.yaml", datedOak(t, "2026-01-15"))
	if err != nil {
		t.Fatal(err)
	}
	got := hullDigest(t, constructed(t, made, "oak"))
	if want := hullDigest(t, builtinOak(t, "winter")); got != want {
		t.Error("the oak by date in January is not the winter oak")
	}
	if got == hullDigest(t, builtinOak(t, "summer")) {
		t.Error("the oak by date in January is the summer oak")
	}
	sources, err := made.ProfileSources()
	if err != nil {
		t.Fatal(err)
	}
	path, _ := filepath.Abs(reaganNormals)
	if _, found := sources[path]; !found {
		t.Errorf("the normals are not among the sources %v", sources)
	}
}

// The stage worked is part of the recipe's digest: two days in the same
// stage give one digest, and a day in another stage a different one.
func TestTheStageWorkedIsInTheRecipesDigest(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	digest := func(day string) string {
		made, err := Read("t.yaml", datedOak(t, day))
		if err != nil {
			t.Fatal(err)
		}
		recipe, _ := made.Recipe("oak")
		return recipe.Digest()
	}
	january := digest("2026-01-15")
	if digest("2026-02-15") != january {
		t.Error("two dormant days give two digests")
	}
	if digest("2026-03-18") == january {
		t.Error("a day in bud and a dormant day give one digest")
	}
}

// An explicit season wins over the date: on a summer day at Reagan an
// oak said to be autumn is made as the autumn oak, beside an oak by date
// that is summer.
func TestAnExplicitSeasonWinsOverTheDate(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	made, err := Read("t.yaml", datedScene([]string{reaganPlace,
		dayLine("2026-07-15"), normalsLine(t)},
		oakRecipe("oak", registryBook, byDate),
		oakRecipe("fall oak", registryBook, "autumn")))
	if err != nil {
		t.Fatal(err)
	}
	if made.recipes["fall oak"].byDate != nil {
		t.Error("the autumn oak was worked by date")
	}
	if got := made.recipes["oak"].byDate.stage; got.Leaves !=
		manufacture.LeafFull {
		t.Errorf("the oak by date is %+v", got)
	}
	got := hullDigest(t, constructed(t, made, "fall oak"))
	if got != hullDigest(t, builtinOak(t, "autumn")) {
		t.Error("the oak said to be autumn is not the autumn oak")
	}
}

// the anti-test: a set with no plant by date reads as it did, and its
// oak is made as it was before profiles named their species. The book
// without its species lines is the book as it was.
func TestASetWithoutByDateMakesThePlantItAlwaysMade(t *testing.T) {
	dir := t.TempDir()
	_, raw, err := manufacture.EmbeddedPlantBook("seasonal")
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, line := range strings.SplitAfter(string(raw), "\n") {
		if !strings.HasPrefix(line, "  species: ") {
			kept = append(kept, line)
		}
	}
	before := filepath.Join(dir, "before.yaml")
	if err := os.WriteFile(before, []byte(strings.Join(kept, "")),
		0o600); err != nil {
		t.Fatal(err)
	}
	made, err := Read(filepath.Join(dir, "t.yaml"), datedScene(
		[]string{reaganPlace, dayLine("2026-07-15")},
		oakRecipe("now", registryBook, "autumn"),
		oakRecipe("then", "before.yaml", "autumn")))
	if err != nil {
		t.Fatal(err)
	}
	if made.recipes["now"].byDate != nil || made.climateNormals != "" {
		t.Error("a set with no plant by date was read by date")
	}
	if hullDigest(t, constructed(t, made, "now")) !=
		hullDigest(t, constructed(t, made, "then")) {
		t.Error("the autumn oak is not made as it was")
	}
	sources, err := made.ProfileSources()
	if err != nil || len(sources) != 1 || sources[before] == [32]byte{} {
		t.Errorf("sources %v, %v; want the old book alone", sources, err)
	}
}

// refused is the refusal of a set, which must name every word given.
func refused(t *testing.T, file string, text []byte, words ...string) {
	t.Helper()
	_, err := Read(file, text)
	if err == nil {
		t.Fatalf("taken; want a refusal naming %q", words)
	}
	for _, word := range words {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("the refusal %q does not name %q", err, word)
		}
	}
}

// A plant by date in a scene with no date is refused, naming the date.
func TestByDateWithoutADateIsRefused(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	refused(t, "t.yaml", datedScene([]string{reaganPlace, normalsLine(t)},
		oakRecipe("oak", registryBook, byDate)),
		"oak", "by-date", "no date")
}

// A plant by date in a scene with no location is refused, naming the
// location, before the sun asks for it.
func TestByDateWithoutAPlaceIsRefused(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	refused(t, "t.yaml", datedScene([]string{dayLine("2026-07-15"),
		normalsLine(t)}, oakRecipe("oak", registryBook, byDate)),
		"oak", "by-date", "no location")
}

// A plant by date in a scene that names no climate normals is refused,
// naming the key.
func TestByDateWithoutClimateIsRefused(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	refused(t, "t.yaml", datedScene([]string{reaganPlace,
		dayLine("2026-07-15")}, oakRecipe("oak", registryBook, byDate)),
		"oak", "by-date", "climate-normals")
}

// Climate normals that cannot be read, or are no normals, are refused,
// naming the key.
func TestUnreadableClimateIsRefused(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	for _, file := range []string{"testdata/climate/absent.csv",
		"testdata/climate/SOURCES.md"} {
		refused(t, "t.yaml", datedScene([]string{reaganPlace,
			dayLine("2026-07-15"), "  climate-normals: " + file + "\n"},
			oakRecipe("oak", registryBook, byDate)),
			"climate-normals", file)
	}
}

// A plant by date whose profile names no species is refused, naming the
// recipe and the profile.
func TestByDateWithoutASpeciesIsRefused(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpOak()))
	dir := t.TempDir()
	_, raw, err := manufacture.EmbeddedPlantBook("seasonal")
	if err != nil {
		t.Fatal(err)
	}
	book := strings.Replace(string(raw), "  species: Quercus lobata\n", "", 1)
	if err := os.WriteFile(filepath.Join(dir, "plants.yaml"), []byte(book),
		0o600); err != nil {
		t.Fatal(err)
	}
	refused(t, filepath.Join(dir, "t.yaml"), datedScene([]string{
		reaganPlace, dayLine("2026-07-15"), normalsLine(t)},
		oakRecipe("oak", "plants.yaml", byDate)),
		"oak", "valley-oak", "names no species")
}

// A plant by date that gophernology does not answer for is refused with
// gophernology's own words: a species the catalogue lacks, and a place
// with no station within 25 km.
func TestByDateGophernologyRefusesIsRefused(t *testing.T) {
	refused(t, "t.yaml", datedOak(t, "2026-07-15"), "oak",
		"Quercus lobata", "not in the catalogue")
	answering(t, gophernology.WithSpecies(madeUpOak()))
	refused(t, "t.yaml", datedScene([]string{sacramentoPlace,
		dayLine("2026-07-15"), normalsLine(t)},
		oakRecipe("oak", registryBook, byDate)),
		"oak", "Quercus lobata", "no climate data")
}

// A leaf stage gophernology does not know is refused, never guessed,
// naming the species, the day, the place and both ends of the stage: an
// oak with no fit for colour, in early October.
func TestByDateAnUnknownStageIsRefused(t *testing.T) {
	oak := madeUpOak()
	delete(oak.Events, season.Colour)
	answering(t, gophernology.WithSpecies(oak))
	refused(t, "t.yaml", datedOak(t, "2026-10-10"), "oak",
		"Quercus lobata", "2026-10-10", "38.8483", "-77.0342",
		"colouring", "full-leaf", "leaf-fall")
}

// The catalogue as it stands has no fitted foliage events, so a plant by
// date for a species in it is refused for no_model.
func TestTheCatalogueAloneRefusesForNoModel(t *testing.T) {
	dir := t.TempDir()
	_, raw, err := manufacture.EmbeddedPlantBook("seasonal")
	if err != nil {
		t.Fatal(err)
	}
	book := strings.Replace(string(raw), "species: Quercus lobata",
		"species: Acer palmatum", 1)
	if err := os.WriteFile(filepath.Join(dir, "plants.yaml"), []byte(book),
		0o600); err != nil {
		t.Fatal(err)
	}
	refused(t, filepath.Join(dir, "t.yaml"), datedScene([]string{
		reaganPlace, dayLine("2026-07-15"), normalsLine(t)},
		oakRecipe("oak", "plants.yaml", byDate)),
		"oak", "Acer palmatum", "no_model")
}

// the anti-test: climate normals named in a scene with no plant by date
// are refused, since nothing reads them.
func TestClimateWithNothingByDateIsRefused(t *testing.T) {
	refused(t, "t.yaml", datedScene([]string{reaganPlace,
		dayLine("2026-07-15"), normalsLine(t)},
		oakRecipe("oak", registryBook, "autumn")),
		"climate-normals", "nothing reads")
}

// the anti-test: a plant with no seasons is refused by date, as it is
// at any season. The set names no schema, so the reader, not the
// schema, is what refuses it.
func TestByDateOnAPlantWithNoSeasonsIsRefused(t *testing.T) {
	text := datedScene([]string{reaganPlace, dayLine("2026-07-15"),
		normalsLine(t)},
		"    redwood: {plant: {family: conifer, "+
			"species: coast-redwood}, season: by-date}\n")
	_, unnamed, _ := strings.Cut(string(text), "\n")
	refused(t, "t.yaml", []byte(unnamed), "coast-redwood", "season")
}
