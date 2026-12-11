package set

import (
	"slices"
	"strings"
	"testing"

	"github.com/janearc/gophernology"
	"github.com/janearc/gophernology/season"
	"github.com/slayer-engine/manufactory/manufacture"
)

// The binomials of the trees drawn by stage, as a recipe names them.
const (
	yoshino = "Prunus × yedoensis"
	elm     = "Ulmus americana"
)

// The warmth, in degree days above 0 °C summed from 1 January, at which
// the made-up Yoshino's bloom opens, peaks and ends. On Reagan National's
// normals they come about 16 March, 28 March and 7 April: the bloom
// opens on bare wood, between bud-break and first leaf, and ends while
// the leaves are opening.
const (
	firstBloomSum = 330
	peakBloomSum  = 480
	endBloomSum   = 600
)

// madeUpYoshino is a Yoshino with the made-up oak's foliage fits and a
// made-up bloom, named as the catalogue names it, so the test answers
// for it in place of the catalogue.
func madeUpYoshino() gophernology.Species {
	cherry := madeUpOak()
	cherry.Name, cherry.Common = yoshino, "Yoshino cherry"
	cherry.Events[season.FirstBloom] = madeUpFit(firstBloomSum)
	cherry.Events[season.PeakBloom] = madeUpFit(peakBloomSum)
	cherry.Events[season.EndBloom] = madeUpFit(endBloomSum)
	return cherry
}

// madeUpElm is an American elm with the made-up oak's foliage fits and
// no bloom at all.
func madeUpElm() gophernology.Species {
	tree := madeUpOak()
	tree.Name, tree.Common = elm, "American elm"
	return tree
}

// treeRecipe is a recipe of a tree drawn by stage, with the words
// beside its plant block as written.
func treeRecipe(name, species, beside string) string {
	return "    " + name + ": {plant: {species: " + species + "}" + beside +
		"}\n"
}

// datedTree is a tree drawn by stage by date at Reagan National, with a
// bloom said beside if one is given.
func datedTree(t *testing.T, species, day, bloom string) []byte {
	t.Helper()
	beside := ", season: by-date"
	if bloom != "" {
		beside += ", bloom: " + bloom
	}
	return datedScene([]string{reaganPlace, dayLine(day), normalsLine(t)},
		treeRecipe("tree", species, beside))
}

// workedStage reads a set and gives the stage its recipe of the name was
// worked to.
func workedStage(t *testing.T, text []byte,
	name string) manufacture.TreeStage {
	t.Helper()
	made, err := Read("t.yaml", text)
	if err != nil {
		t.Fatal(err)
	}
	if made.recipes[name].byDate == nil {
		t.Fatalf("recipe %s is not by date", name)
	}
	return made.recipes[name].byDate.stage
}

// stagedKind is the manufactory's tree of a species at a stage.
func stagedKind(t *testing.T, species string,
	stage manufacture.TreeStage) manufacture.Kind {
	t.Helper()
	row, err := manufacture.StagedTree(species)
	if err != nil {
		t.Fatal(err)
	}
	staged, err := manufacture.WithStage(row, stage)
	if err != nil {
		t.Fatal(err)
	}
	return staged
}

// The table is total over gophernology's stages and statuses: every
// known leaf stage has a row and every known bloom status a column in
// it, each giving words the manufactory draws; the unknowns have none.
func TestTheStageTableIsTotal(t *testing.T) {
	stages := []season.LeafStage{season.Dormant, season.BudBreaking,
		season.LeafOut, season.InFullLeaf, season.Colouring, season.Falling,
		season.LeafStageUnknown}
	statuses := []season.BloomStatus{season.PreBloom, season.InBloom,
		season.PostBloom, season.BloomUnknown}
	for _, stage := range stages {
		leaves, found := drawnLeaves(true, stage)
		if found != (stage != season.LeafStageUnknown) {
			t.Errorf("%s has a row: %v", stage, found)
			continue
		}
		if !found {
			continue
		}
		if !slices.Contains(manufacture.LeafStageNames(), leaves.leaves) {
			t.Errorf("%s draws leaves %q", stage, leaves.leaves)
		}
		for _, status := range statuses {
			bloom, found := drawnBloom(true, leaves, status)
			if found != (status != season.BloomUnknown) {
				t.Errorf("%s, %s has a column: %v", stage, status, found)
			}
			if found && !slices.Contains(manufacture.BloomStageNames(),
				bloom) {
				t.Errorf("%s, %s draws bloom %q", stage, status, bloom)
			}
		}
	}
	if len(drawnStages) != len(stages)-1 {
		t.Errorf("the table has %d rows, want %d", len(drawnStages),
			len(stages)-1)
	}
}

// Each leaf stage draws its own leaves, and a tree that flowers is in
// bloom on its wood in bloom, with petals down after it while its leaves
// break and open, and with none once in full leaf or bare.
func TestTheStageTableDrawsTheYear(t *testing.T) {
	want := map[season.LeafStage][3]string{
		season.Dormant: {manufacture.LeafDormant, open, shut},
		season.BudBreaking: {manufacture.LeafBudBreak, open,
			fallen},
		season.LeafOut:    {manufacture.LeafOut, open, fallen},
		season.InFullLeaf: {manufacture.LeafFull, open, shut},
		season.Colouring:  {manufacture.LeafColouring, open, shut},
		season.Falling:    {manufacture.LeafFalling, open, shut},
	}
	for stage, row := range want {
		leaves, _ := drawnLeaves(true, stage)
		during, _ := drawnBloom(true, leaves, season.InBloom)
		after, _ := drawnBloom(true, leaves, season.PostBloom)
		before, _ := drawnBloom(true, leaves, season.PreBloom)
		if leaves.leaves != row[0] || during != row[1] || after != row[2] ||
			before != shut {
			t.Errorf("%s draws %s, %s before, %s in, %s after", stage,
				leaves.leaves, before, during, after)
		}
	}
}

// A plant without flowers is drawn with none whatever gophernology says
// of its bloom, the unknown status too: its bloom is not asked.
func TestAPlantWithoutFlowersIsNeverInBloom(t *testing.T) {
	leaves, _ := drawnLeaves(true, season.LeafOut)
	for _, status := range []season.BloomStatus{season.PreBloom,
		season.InBloom, season.PostBloom, season.BloomUnknown} {
		if bloom, found := drawnBloom(false, leaves, status); !found ||
			bloom != shut {
			t.Errorf("%s gives %q, %v", status, bloom, found)
		}
	}
}

// A plant that keeps its leaves is in full leaf whatever its stage, the
// unknown one too: its leaves are not in question.
func TestAnEvergreenIsInFullLeafInEveryStage(t *testing.T) {
	for _, stage := range []season.LeafStage{season.Dormant,
		season.BudBreaking, season.LeafOut, season.InFullLeaf,
		season.Colouring, season.Falling, season.LeafStageUnknown} {
		leaves, found := drawnLeaves(false, stage)
		if !found || leaves.leaves != manufacture.LeafFull {
			t.Errorf("an evergreen %s is %q, %v", stage, leaves.leaves,
				found)
		}
	}
}

// the anti-test: a deciduous plant in the unknown stage, or in a stage
// no table names, has no leaves drawn; a flowering one with an unknown
// bloom, or a status the table does not name, has no bloom. None is
// guessed.
func TestAnUnknownStageOrBloomIsNotDrawn(t *testing.T) {
	for _, stage := range []season.LeafStage{season.LeafStageUnknown,
		season.LeafStage("half-leaf")} {
		if leaves, found := drawnLeaves(true, stage); found {
			t.Errorf("%s draws %q", stage, leaves.leaves)
		}
	}
	leaves, _ := drawnLeaves(true, season.LeafOut)
	for _, status := range []season.BloomStatus{season.BloomUnknown,
		season.BloomStatus("half-open")} {
		if bloom, found := drawnBloom(true, leaves, status); found {
			t.Errorf("%s draws %q", status, bloom)
		}
	}
}

// By date, the made-up Yoshino at Reagan National follows its year:
// bare in January, in bloom on breaking buds and then over opening
// leaves in March, its petals down in late April as its leaves open, in
// full leaf in July and falling in November.
func TestAYoshinoByDateFollowsItsYear(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpYoshino()))
	for day, want := range map[string]manufacture.TreeStage{
		"2026-01-15": {Leaves: manufacture.LeafDormant, Bloom: shut},
		"2026-03-20": {Leaves: manufacture.LeafBudBreak, Bloom: open},
		"2026-03-28": {Leaves: manufacture.LeafOut, Bloom: open},
		"2026-04-20": {Leaves: manufacture.LeafOut, Bloom: fallen},
		"2026-07-15": {Leaves: manufacture.LeafFull, Bloom: shut},
		"2026-11-05": {Leaves: manufacture.LeafFalling, Bloom: shut},
	} {
		got := workedStage(t, datedTree(t, yoshino, day, ""), "tree")
		if got != want {
			t.Errorf("%s: by date is %+v, want %+v", day, got, want)
		}
	}
}

// A tree by date is the manufactory's tree at the stage worked, and its
// digest carries the stage: the same stage on two days is one recipe.
func TestATreeByDateIsTheTreeAtItsStage(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpYoshino()))
	made, err := Read("t.yaml", datedTree(t, yoshino, "2026-03-28", ""))
	if err != nil {
		t.Fatal(err)
	}
	want := stagedKind(t, yoshino, manufacture.TreeStage{
		Leaves: manufacture.LeafOut, Bloom: open})
	if hullDigest(t, constructed(t, made, "tree")) != hullDigest(t, want) {
		t.Error("the Yoshino on 28 March is not the leafing tree in bloom")
	}
	digest := func(day string) string {
		read, err := Read("t.yaml", datedTree(t, yoshino, day, ""))
		if err != nil {
			t.Fatal(err)
		}
		recipe, _ := read.Recipe("tree")
		return recipe.Digest()
	}
	if digest("2026-01-15") != digest("2026-02-15") {
		t.Error("two dormant days give two digests")
	}
	if digest("2026-01-15") == digest("2026-03-28") {
		t.Error("a dormant day and a day in bloom give one digest")
	}
}

// A tree that draws no flowers is drawn by date with none, though
// gophernology knows nothing of its bloom.
func TestAnElmByDateNeedsNoBloom(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpElm()))
	got := workedStage(t, datedTree(t, elm, "2026-04-10", ""), "tree")
	want := manufacture.TreeStage{Leaves: manufacture.LeafOut, Bloom: shut}
	if got != want {
		t.Errorf("the elm on 10 April is %+v, want %+v", got, want)
	}
}

// A bloom gophernology does not know is refused for a tree that
// flowers, naming the species, the day and gophernology's reason; a
// bloom the recipe says wins, and asks nothing of gophernology's.
func TestAnUnknownBloomIsRefusedAndASaidBloomWins(t *testing.T) {
	cherry := madeUpYoshino()
	for _, event := range season.FloweringOrder {
		delete(cherry.Events, event)
	}
	answering(t, gophernology.WithSpecies(cherry))
	refused(t, "t.yaml", datedTree(t, yoshino, "2026-03-28", ""), "tree",
		yoshino, "2026-03-28", "in bloom", "no_model")
	got := workedStage(t, datedTree(t, yoshino, "2026-03-28", fallen),
		"tree")
	want := manufacture.TreeStage{Leaves: manufacture.LeafOut,
		Bloom: fallen}
	if got != want {
		t.Errorf("the Yoshino said to be %s is %+v", fallen, got)
	}
}

// A stage the recipe says wins over the date: on a summer day a Yoshino
// said to be breaking bud is that tree, and is not worked by date.
func TestAnExplicitStageWinsOverTheDate(t *testing.T) {
	answering(t, gophernology.WithSpecies(madeUpYoshino()))
	made, err := Read("t.yaml", datedScene([]string{reaganPlace,
		dayLine("2026-07-15"), normalsLine(t)},
		treeRecipe("dated", yoshino, ", season: by-date"),
		treeRecipe("said", yoshino,
			", season: bud-break, bloom: in-bloom")))
	if err != nil {
		t.Fatal(err)
	}
	if made.recipes["said"].byDate != nil {
		t.Error("the Yoshino said to be in bud was worked by date")
	}
	want := stagedKind(t, yoshino, manufacture.TreeStage{
		Leaves: manufacture.LeafBudBreak, Bloom: open})
	if hullDigest(t, constructed(t, made, "said")) != hullDigest(t, want) {
		t.Error("the Yoshino said to be in bud is not the tree in bud")
	}
}

// summerDay is a scene's place and day with nothing by date: Reagan
// National on 15 July.
func summerDay() []string {
	return []string{reaganPlace, dayLine("2026-07-15")}
}

// A tree drawn by stage with no season is in full leaf, not in bloom;
// and a profile plant takes a leaf stage too: the oak in bud is not the
// summer oak.
func TestAStagedRecipeWithoutASeasonIsInFullLeaf(t *testing.T) {
	made, err := Read("t.yaml", datedScene(summerDay(),
		treeRecipe("tree", elm, ""),
		oakRecipe("oak", registryBook, manufacture.LeafBudBreak)))
	if err != nil {
		t.Fatal(err)
	}
	want := stagedKind(t, elm, manufacture.TreeStage{
		Leaves: manufacture.LeafFull})
	if hullDigest(t, constructed(t, made, "tree")) != hullDigest(t, want) {
		t.Error("the elm with no season is not in full leaf")
	}
	if hullDigest(t, constructed(t, made, "oak")) ==
		hullDigest(t, builtinOak(t, "summer")) {
		t.Error("the oak said to be in bud is the summer oak")
	}
}

// the anti-test: a tree drawn by stage refuses a season, a
// representation and a species it does not draw, and a tree without
// flowers refuses a bloom, said or beside by-date. Each is refused by
// the schema in a set that names it, and by the reader, in its own
// words, in one that names none.
func TestWhatAStagedTreeDoesNotTakeIsRefused(t *testing.T) {
	for _, row := range []struct {
		recipe string
		words  []string
	}{
		{treeRecipe("tree", yoshino, ", season: summer"),
			[]string{"tree", "summer", manufacture.LeafOut}},
		{"    tree: {plant: {species: " + elm +
			", representation: shoot}}\n",
			[]string{"tree", "representation"}},
		{treeRecipe("tree", "Quercus lobata", ""),
			[]string{"tree", "Quercus lobata", yoshino}},
		{treeRecipe("tree", elm, ", bloom: in-bloom"),
			[]string{"tree", "no flowers"}},
		{treeRecipe("tree", elm, ", season: by-date, bloom: in-bloom"),
			[]string{"tree", "no flowers"}},
		{oakRecipe("oak", registryBook, manufacture.LeafOut+
			", bloom: in-bloom"), []string{"valley-oak", "no flowers"}},
	} {
		text := datedScene(summerDay(), row.recipe)
		refused(t, "t.yaml", text, "jsonschema validation failed")
		_, unnamed, _ := strings.Cut(string(text), "\n")
		refused(t, "t.yaml", []byte(unnamed), row.words...)
	}
}
