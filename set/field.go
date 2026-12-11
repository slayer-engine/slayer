package set

import (
	"fmt"
	"math"
	"slices"
	"time"

	yaml "gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/manufactory/registry"
)

// A set may sow fields on its terrain: a crop in rows over a rectangle or
// a polygon of ground, the crop a profile from a book of cereals, staged
// by the scene's date. Everything about the crop is its book's; where the
// field lies and how its rows run is the set's.

// the bounds of a field's keys
const (
	// closestRows and widestRows bound how far apart a field's rows are,
	// metres: a drilled cereal's and past any row crop's. Picked.
	closestRows = 0.1
	widestRows  = 5
	// closestPlants and widestPlants bound how far apart the places in a
	// row are, metres. Picked.
	closestPlants = 0.02
	widestPlants  = 5
	// farthestLevel is the most a field's near or far may be, metres.
	// Picked: past any field a camera sees as more than a colour.
	farthestLevel = 5000
	// leastCorners and mostCorners bound how many corners an outline may
	// have. Defined: a triangle; picked: a field of many sides.
	leastCorners = 3
	mostCorners  = 64
	// mostHeading is a whole turn, degrees. Defined.
	mostHeading = 360
)

// Field is a crop sown in rows on the terrain, in the terrain's metres:
// east from its west edge and north from its south edge, as things are.
type Field struct {
	name, book, species string
	profile             cereals.Profile
	growth              cereals.Growth
	corners             [][2]float64
	heading             float64
	rows, spacing       float64
	near, far           float64
	seed                uint64
}

// Fields is every field the set sows, in the order written.
func (made Set) Fields() []Field { return slices.Clone(made.fields) }

// Name is the field's name, as the set gives it.
func (made Field) Name() string { return made.name }

// Book is the book the crop's profile was read from, as the set names it.
func (made Field) Book() string { return made.book }

// Species is the crop's profile's kind in its book.
func (made Field) Species() string { return made.species }

// Profile is the crop's profile, as its book says it.
func (made Field) Profile() cereals.Profile { return made.profile }

// Growth is how far the crop has grown on the scene's date.
func (made Field) Growth() cereals.Growth { return made.growth }

// Corners is the field's outline, each [east, north], in order round it:
// the corners the set says, or a rectangle's from its west and south
// corner round.
func (made Field) Corners() [][2]float64 { return slices.Clone(made.corners) }

// Heading is the way the rows run, degrees clockwise from north.
func (made Field) Heading() float64 { return made.heading }

// Rows is how far apart the rows are, metres.
func (made Field) Rows() float64 { return made.rows }

// Spacing is how far apart the places in a row are, metres.
func (made Field) Spacing() float64 { return made.spacing }

// Near is how far from the camera, metres, the plants are drawn at demo.
func (made Field) Near() float64 { return made.near }

// Far is how far from the camera, metres, the plants are drawn at quick;
// past it they are drawn at hull.
func (made Field) Far() float64 { return made.far }

// Seed is the number every plant and every place is drawn from.
func (made Field) Seed() uint64 { return made.seed }

// Along is the way the rows run, [east, north].
func (made Field) Along() [2]float64 {
	turn := made.heading * math.Pi / (mostHeading / 2)
	return [2]float64{math.Sin(turn), math.Cos(turn)}
}

// fields reads each field, by its name: its crop, its outline, its rows,
// the spacing of its places and its seed are said, its levels' reaches
// the cereals' own where it says none; and it walks no more places than
// the cereals' cap.
func (reading reader) fields(_, value *yaml.Node) error {
	return reading.each(value, func(name, block *yaml.Node) error {
		made := Field{name: name.Value, near: cereals.DemoWithin,
			far: cereals.QuickWithin}
		var rectangle *area
		err := reading.keys(block, reading.fieldKeys(&made, &rectangle), nil)
		if err == nil {
			err = reading.all(block, "a field", "crop", "rows", "spacing",
				"seed")
		}
		if err == nil {
			err = reading.outlined(block, &made, rectangle)
		}
		if err == nil {
			err = reading.sown(block, made)
		}
		reading.set.fields = append(reading.set.fields, made)
		return err
	})
}

// fieldKeys is the steps that read a field's keys into it, and its
// rectangle where it says one.
func (reading reader) fieldKeys(made *Field,
	rectangle **area) map[string]step {
	return map[string]step{
		"crop":    reading.crop(made),
		"area":    reading.rectangle(rectangle),
		"corners": reading.corners(&made.corners),
		"rows":    reading.rowsOf(made),
		"spacing": reading.quantity(&made.spacing, "m", closestPlants,
			widestPlants),
		"near": reading.quantity(&made.near, "m", 0, farthestLevel),
		"far":  reading.quantity(&made.far, "m", 0, farthestLevel),
		"seed": reading.swardSeed(&made.seed),
	}
}

// rowsOf is a step that reads a field's rows: the way they run and how
// far apart they are, both said.
func (reading reader) rowsOf(made *Field) step {
	return func(_, value *yaml.Node) error {
		if err := reading.keys(value, reading.rowKeys(made), nil); err != nil {
			return err
		}
		return reading.all(value, "a field's rows", "heading", "spacing")
	}
}

// rowKeys is the steps that read a field's rows.
func (reading reader) rowKeys(made *Field) map[string]step {
	return map[string]step{
		"heading": reading.quantity(&made.heading, "deg", 0, mostHeading),
		"spacing": reading.quantity(&made.rows, "m", closestRows, widestRows),
	}
}

// crop is a step that reads a field's crop: the book its profile is in,
// relative to the set or the one slayer carries, and its kind there.
func (reading reader) crop(made *Field) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, reading.cropKeys(made), nil)
		if err == nil {
			err = reading.all(value, "a field's crop", "species")
		}
		if err != nil {
			return err
		}
		if made.book == "" {
			return reading.registeredCrop(value, made)
		}
		if registry.IsBookPath(made.book) {
			return reading.refuseManufactoryBook(value, "cereal", made.book)
		}
		book, err := reading.cerealBook(made.book)
		if err != nil {
			return reading.refuse(value, "the crop's book: %v", err)
		}
		profile, found := book.Get(made.species)
		if !found {
			return reading.refuse(value, "the crop's book has no %q; it "+
				"has %v", made.species, book.Kinds())
		}
		made.profile = profile
		return nil
	}
}

// registeredCrop gives a field the crop profile the registry holds for
// its species: a cereal is a crop laid in rows, not a built thing.
func (reading reader) registeredCrop(at *yaml.Node, made *Field) error {
	entry, err := registeredEntry("cereal", made.species)
	if err != nil {
		return reading.refuse(at, "the crop: %v", err)
	}
	profile, err := entry.Crop()
	if err != nil {
		return reading.refuse(at, "the crop: %v", err)
	}
	made.profile = profile
	return nil
}

// cropKeys is the steps that read a field's crop.
func (reading reader) cropKeys(made *Field) map[string]step {
	return map[string]step{
		"file":    reading.text(&made.book),
		"species": reading.text(&made.species),
	}
}

// cerealBook is the book of cereals a crop names, a file read as a
// profile book is. Manufactory's own book is asked of the registry.
func (reading reader) cerealBook(file string) (*cereals.Book, error) {
	path, raw, err := reading.profileFile(file)
	if err != nil {
		return nil, err
	}
	return cereals.Read(path, raw)
}

// corners is a step that reads an outline's corners: a list of
// leastCorners to mostCorners places, each [east, north].
func (reading reader) corners(into *[][2]float64) step {
	return reading.placeList(into, leastCorners, "corners")
}

// placeList is a step that reads a list of least to mostCorners places,
// each [east, north], refused as what it is where it is not.
func (reading reader) placeList(into *[][2]float64, least int,
	what string) step {
	return func(name, list *yaml.Node) error {
		if list.Kind != yaml.SequenceNode || len(list.Content) < least ||
			len(list.Content) > mostCorners {
			return reading.refuse(list, "%s is a list of %d to %d "+
				"places, each [east, north]", what, least, mostCorners)
		}
		for _, row := range list.Content {
			if row.Kind != yaml.SequenceNode || len(row.Content) != 2 {
				return reading.refuse(row, "a corner is [east, north]")
			}
			var corner [2]float64
			for at, each := range row.Content {
				if err := reading.number(&corner[at], -farthest,
					farthest)(name, each); err != nil {
					return err
				}
			}
			*into = append(*into, corner)
		}
		return nil
	}
}

// outlined is a field's outline from its rectangle or its corners, one of
// the two, refused where its corners hold no ground.
func (reading reader) outlined(block *yaml.Node, made *Field,
	rectangle *area) error {
	if says(block, "area") == says(block, "corners") {
		return reading.refuse(block, "a field says area or corners, one "+
			"of the two")
	}
	if rectangle != nil {
		made.corners = [][2]float64{{rectangle.west, rectangle.south},
			{rectangle.east, rectangle.south}, {rectangle.east, rectangle.north},
			{rectangle.west, rectangle.north}}
	}
	if cereals.Area(made.corners) <= 0 {
		return reading.refuse(block, "the field's corners hold no ground: "+
			"they lie on one line")
	}
	return nil
}

// sown refuses a field whose near is farther than its far, or whose rows
// walk more places than the cereals' cap.
func (reading reader) sown(block *yaml.Node, made Field) error {
	if made.near > made.far {
		return reading.refuse(block, "the field's near, %g m, is farther "+
			"than its far, %g m", made.near, made.far)
	}
	places := cereals.Places(made.corners, made.Along(), made.rows,
		made.spacing)
	if places > cereals.MostPlants {
		return reading.refuse(block, "the field's rows %g m apart with a "+
			"place every %g m walk %.0f places, past the most, %d: say a "+
			"smaller field or wider spacings", made.rows, made.spacing,
			places, cereals.MostPlants)
	}
	return nil
}

// foundFields refuses a field on a set with no terrain to sow it on or no
// date to stage it by, and works each field's growth on the set's date.
func (reading reader) foundFields() error {
	for index, made := range reading.set.fields {
		switch {
		case reading.set.terrain == nil:
			return fmt.Errorf("%s: field %s is sown on the terrain, and the "+
				"set has none", reading.file, made.name)
		case reading.set.when == nil:
			return fmt.Errorf("%s: field %s is staged by the scene's date, "+
				"and the scene says none", reading.file, made.name)
		}
		day := *reading.set.when
		reading.set.fields[index].growth = made.profile.On(
			time.Month(day.month), day.of)
	}
	return nil
}
