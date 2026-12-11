package set_test

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/daylight"
	"github.com/slayer-engine/slayer/set"
	yaml "gopkg.in/yaml.v3"
)

// The distillery's luminarias, read from the slayer-sets repository: the
// set, its bundle's moments, and the assemblies whose walks they line.
const (
	distillerySet  = "distillery/distillery.yaml"
	distilleryYaz  = "distillery/yaz.yaml"
	walkFrameEast  = 1672 // the stair's and the walks' frame: east 1672,
	walkFrameNorth = 1324 // north 1324; x east, y up, z south
)

// lowestWalk and highestWalk are where the walk ends at the water and at
// the court, [x, z] in the stair's frame: the sea walk's last tread's head
// (sea-walk.yaml, flight 19 at 20 m) and the stair's last tread's head
// (hillside-stair.yaml, flight 8 at 5.13 m).
var (
	lowestWalk  = [2]float64{-754.70, 375.83}
	highestWalk = [2]float64{103.06, -30.16}
)

const (
	// endReach is the farthest the first and last bags may stand from
	// the walk's ends, in metres: a bag stands 0.75 m into its flight and
	// 1.13 m off its middle.
	endReach = 2
	// spacing and spacingSlack are how far apart a line's bags stand,
	// across the ground, and how far from that a pair may be, metres.
	spacing, spacingSlack = 1.5, .1
	// tooNear is the nearest two bags may stand, metres.
	tooNear = .5
	// treadMiddle is how far from a tread's or a terrace's middle the
	// middle of the walk runs, metres: no bag stands nearer it.
	treadMiddle = .9
	// onTop is how near a bag's foot is to the top it stands on, metres.
	onTop = .005
	// sandName and walkNames are the materials of a bag's sand and of
	// what the walk is made of, a tread, a landing or a terrace.
	sandName = "dry sand"
)

// walkNames are the materials a bag may stand on: the walk's own.
var walkNames = map[string]bool{"asphalt": true, "weathered concrete": true}

// walkRecipes are the recipes whose walks the luminarias line, and
// whether each stands in the stair's frame.
var walkRecipes = []struct {
	name    string
	stairly bool
}{{"sea walk", true}, {"lower walk", true}, {"arbor", false},
	{"hillside stair", true}}

// support is a box of the walk a bag may stand on, where it stands and
// its half size.
type support struct {
	at   maths.Subspace
	half maths.Vec
}

// madeWalk is a walk assembly of the set made, its things where they
// stand in its own frame and its lights.
func madeWalk(t *testing.T, read set.Set, name string) ([]thing.Thing,
	int) {
	t.Helper()
	recipe, ok := read.Recipe(name)
	if !ok {
		t.Fatalf("the set has no recipe %q", name)
	}
	row, err := recipe.Construction()
	if err != nil {
		t.Fatal(err)
	}
	made, err := manufacture.Make(*row, manufacture.Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return things, len(made.Descriptions())
}

// boxOf is a box's place and its half size, from its mesh's corners; a
// thing of no mesh has none.
func boxOf(each thing.Thing) support {
	var half maths.Vec
	skin, meshed := each.Shape.(*mesh.Mesh)
	if !meshed {
		return support{at: each.Motion.At(0)}
	}
	for _, corner := range skin.Points() {
		half = maths.V(math.Max(half.X, math.Abs(corner.X)),
			math.Max(half.Y, math.Abs(corner.Y)),
			math.Max(half.Z, math.Abs(corner.Z)))
	}
	return support{at: each.Motion.At(0), half: half}
}

// feetAndSupports is where each bag's foot stands, the middle of its
// sand's underside, and the boxes of the walk.
func feetAndSupports(things []thing.Thing) ([]maths.Vec, []support) {
	var feet []maths.Vec
	var under []support
	for _, each := range things {
		switch {
		case each.Material != nil && each.Material.Name == sandName:
			box := boxOf(each)
			feet = append(feet, box.at.Out(maths.V(0, -box.half.Y, 0)))
		case each.Material != nil && walkNames[each.Material.Name]:
			under = append(under, boxOf(each))
		}
	}
	return feet, under
}

// standsOn is the box a foot stands on the top of, whether it stands on
// one, and whether it stands off the walk's middle there.
func standsOn(foot maths.Vec, under []support) (bool, bool) {
	for _, box := range under {
		local := box.at.In(foot)
		if math.Abs(local.X) <= box.half.X && math.Abs(local.Z) <=
			box.half.Z && math.Abs(local.Y-box.half.Y) <= onTop {
			square := math.Abs(box.half.X-box.half.Z) < onTop
			return true, square || math.Abs(local.Z) >= treadMiddle
		}
	}
	return false, false
}

// across is how far apart two places are over the ground.
func across(one, other maths.Vec) float64 {
	return math.Hypot(one.X-other.X, one.Z-other.Z)
}

// spaced is why a foot is not a spacing from the next bag of its line
// and clear of every other, or nothing.
func spaced(index int, feet []maths.Vec) string {
	mate := false
	for other, there := range feet {
		if other == index {
			continue
		}
		apart := across(feet[index], there)
		if apart < tooNear {
			return "stands on another bag"
		}
		mate = mate || math.Abs(apart-spacing) <= spacingSlack
	}
	if !mate {
		return "has no bag 1.5 m from it"
	}
	return ""
}

// inside is whether a point [east, north] is inside an outline.
func inside(east, north float64, outline [][2]float64) bool {
	in := false
	for i, j := 0, len(outline)-1; i < len(outline); j, i = i, i+1 {
		a, b := outline[i], outline[j]
		if (a[1] > north) != (b[1] > north) && east < (b[0]-a[0])*
			(north-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// TestTheLuminariasLineTheWalk makes every walk of the distillery and
// finds each of its luminarias standing on the top of a tread, a landing
// or the arbor's terrace, off the walk's middle, 1.5 m from the next of
// its line and clear of the rest, one lamp a bag; none on a terrace's
// ground, where the corn and its channels are; the first by the water
// and the last by the court; and the walk made again the same.
func TestTheLuminariasLineTheWalk(t *testing.T) {
	file := movedSet(t, distillerySet)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	ground, _ := read.Ground()
	lowest, highest, count := math.Inf(1), math.Inf(1), 0
	for _, walk := range walkRecipes {
		things, lamps := madeWalk(t, read, walk.name)
		feet, under := feetAndSupports(things)
		if len(feet) == 0 || lamps != len(feet) {
			t.Errorf("%s: %d bags and %d lamps", walk.name, len(feet), lamps)
		}
		count += len(feet)
		for index, foot := range feet {
			on, edge := standsOn(foot, under)
			if !on || !edge {
				t.Errorf("%s: the bag at %v stands on the walk %v, at its "+
					"edge %v", walk.name, foot, on, edge)
			}
			if why := spaced(index, feet); why != "" {
				t.Errorf("%s: the bag at %v %s", walk.name, foot, why)
			}
			if !walk.stairly {
				continue
			}
			east, north := walkFrameEast+foot.X, walkFrameNorth-foot.Z
			for _, flight := range ground.Terraces() {
				if inside(east, north, flight.Outline) {
					t.Errorf("the bag at %.1f, %.1f stands in %s", east,
						north, flight.Name)
				}
			}
			lowest = math.Min(lowest, math.Hypot(foot.X-lowestWalk[0],
				foot.Z-lowestWalk[1]))
			highest = math.Min(highest, math.Hypot(foot.X-highestWalk[0],
				foot.Z-highestWalk[1]))
		}
	}
	if lowest > endReach || highest > endReach {
		t.Errorf("the nearest bags stand %.2f m from the water's end and "+
			"%.2f m from the court's", lowest, highest)
	}
	again, _ := madeWalk(t, read, "lower walk")
	first, _ := madeWalk(t, read, "lower walk")
	one, _ := feetAndSupports(first)
	other, _ := feetAndSupports(again)
	for index := range one {
		if one[index] != other[index] {
			t.Fatalf("the lower walk's bag %d stands at %v, then %v",
				index, one[index], other[index])
		}
	}
	t.Logf("%d luminarias along the walk", count)
}

// yazMoments is the moments a bundle's views are drawn at.
type yazMoments struct {
	Cameras map[string]struct {
		When *struct {
			Date      string `yaml:"date"`
			TimeOfDay int    `yaml:"timeofday"`
			Offset    struct {
				Value float64 `yaml:"value"`
			} `yaml:"utc-offset"`
		} `yaml:"when"`
	} `yaml:"cameras"`
}

// setPlace is where a set's scene stands.
type setPlace struct {
	Scene struct {
		Location struct {
			Lat float64 `yaml:"lat"`
			Lon float64 `yaml:"lon"`
		} `yaml:"location"`
	} `yaml:"scene"`
}

const (
	// sunsetDepth is how far under the horizon the sun's middle is at
	// sunset, in degrees: its radius and the air's bending at the
	// horizon, the almanacs' 0.833.
	sunsetDepth = -.833
	// darkDepth is how far under it the sun is at full dark: astronomical
	// twilight's end, 18 degrees.
	darkDepth = -18
	// duskLeast and duskMost bound how long after sunset the dusk moment
	// is: about an hour, as the brief asks, picked to ten minutes.
	duskLeast, duskMost = 50 * time.Minute, 70 * time.Minute
	// clockHundreds is how a clock time is written: hours, then minutes.
	clockHundreds = 100
	// sunsetFrom is the hour a search for the evening's sunset starts.
	sunsetFrom = 12
	// minutesSearched is how long the search looks, in minutes: to
	// midnight.
	minutesSearched = 12 * 60
)

// TestTheDuskMomentIsAnHourAfterSunset finds the evening's sunset on the
// set's day by the set's own sun, the place's sun from scene/daylight a
// minute at a time, and every luminarias view of the bundle an hour after
// it, but the dark one, at which the sun is past full dark.
func TestTheDuskMomentIsAnHourAfterSunset(t *testing.T) {
	var place setPlace
	var moments yazMoments
	for file, into := range map[string]any{distillerySet: &place,
		distilleryYaz: &moments} {
		raw, err := os.ReadFile(movedSet(t, file))
		if err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(raw, into); err != nil {
			t.Fatal(err)
		}
	}
	at := place.Scene.Location
	seen := 0
	for name, view := range moments.Cameras {
		if !strings.HasPrefix(name, "luminarias") || view.When == nil {
			continue
		}
		seen++
		zone := time.FixedZone("set", int(view.When.Offset.Value*
			time.Hour.Seconds()))
		day, err := time.ParseInLocation(time.DateOnly, view.When.Date, zone)
		if err != nil {
			t.Fatal(err)
		}
		moment := day.Add(time.Duration(view.When.TimeOfDay/clockHundreds)*
			time.Hour + time.Duration(view.When.TimeOfDay%clockHundreds)*
			time.Minute)
		sunset := day.Add(sunsetFrom * time.Hour)
		for range minutesSearched {
			sun, err := daylight.Sun(at.Lat, at.Lon, sunset)
			if err != nil {
				t.Fatal(err)
			}
			if sun.Altitude < sunsetDepth {
				break
			}
			sunset = sunset.Add(time.Minute)
		}
		sun, err := daylight.Sun(at.Lat, at.Lon, moment)
		if err != nil {
			t.Fatal(err)
		}
		after := moment.Sub(sunset)
		t.Logf("%s: sunset %s, the view at %s, the sun %.2f degrees", name,
			sunset.Format("15:04"), moment.Format("15:04"), sun.Altitude)
		dark := strings.HasSuffix(name, "dark")
		if dark && !(sun.Altitude < darkDepth) {
			t.Errorf("%s: the sun is %.2f degrees down, not dark", name,
				sun.Altitude)
		}
		if !dark && (after < duskLeast || after > duskMost) {
			t.Errorf("%s: drawn %v after sunset, not about an hour", name,
				after)
		}
	}
	if seen == 0 {
		t.Error("the bundle has no luminarias views")
	}
}
