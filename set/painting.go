package set

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/slayer-engine/ninjafilm/crystal"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/trace/extant"
	yaml "gopkg.in/yaml.v3"
)

type PaintLamp struct {
	Name    string
	Carries film.Carries
}
type Portal struct {
	Thing       string
	Front, Back Crossing
}
type Crossing struct {
	Hand       *string
	Stack      extant.Stacking
	Extant     *extant.Kind
	Cone, Soft float64
	Place      *maths.Subspace
	Moment     *time.Duration
	Screen     *PortalScreen
}
type PortalScreen struct {
	View  extant.Kind
	Cell  float64
	Grain *PortalGrain
}
type PortalGrain struct {
	Crystal crystal.Crystal
	Seed    uint64
}

// HasPainting reports whether the set carries any painting: a lamp that
// carries a hand or extant, or a portal.
func (made Set) HasPainting() bool { return len(made.paintLamps)+len(made.portals) > 0 }

// PaintLamps returns the carrying lamps in the order the set names them.
// The list and the hand and extant each lamp points to are copies, so the
// caller may change them without changing the set.
func (made Set) PaintLamps() []PaintLamp {
	lamps := slices.Clone(made.paintLamps)
	for i := range lamps {
		c := &lamps[i].Carries
		c.Hand = paintCopy(c.Hand)
		c.Extant = paintCopy(c.Extant)
	}
	return lamps
}

// Portals returns the set's portals in order. Each side of each portal is
// a deep copy, down to the screen and grain, so the caller may change
// them without changing the set.
func (made Set) Portals() []Portal {
	portals := slices.Clone(made.portals)
	for i := range portals {
		for _, c := range []*Crossing{&portals[i].Front, &portals[i].Back} {
			c.Hand = paintCopy(c.Hand)
			c.Extant = paintCopy(c.Extant)
			c.Place = paintCopy(c.Place)
			c.Moment = paintCopy(c.Moment)
			c.Screen = paintCopy(c.Screen)
			if c.Screen != nil {
				c.Screen.Grain = paintCopy(c.Screen.Grain)
			}
		}
	}
	return portals
}

// paintCopy returns a pointer to a copy of what v points to, or nil for
// nil. It copies one level, which is enough for plain values.
func paintCopy[T any](v *T) *T {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

// paintLamps reads the set's list of carrying lamps. Each needs a name and
// a carries block holding a hand or a world extant, with an optional stack
// mode and reach. It refuses a malformed entry or a lamp named twice.
func (reading reader) paintLamps(key, list *yaml.Node) error {
	if list.Kind != yaml.SequenceNode {
		return reading.refuse(list, "%s takes a list of named lamps", key.Value)
	}
	for _, block := range list.Content {
		var lamp PaintLamp
		if err := reading.keys(block, map[string]step{"name": reading.paintName(&lamp.Name), "carries": func(_, v *yaml.Node) error {
			c := &lamp.Carries
			if err := reading.keys(v, map[string]step{"hand": reading.paintHand(&c.Hand), "stack": reading.paintStack(&c.Stack), "extant": reading.worldKind(&c.Extant), "accrue": reading.paintAccrue(&c.Accrue), "reach": func(k, n *yaml.Node) error {
				if err := reading.only("direct", "bounced")(k, n); err != nil {
					return err
				}
				if n.Value == "bounced" {
					c.Reach = film.ReachBounced
				}
				return nil
			}}, nil); err != nil {
				return err
			}
			if c.Hand == nil && (c.Extant == nil || says(v, "stack")) {
				return reading.refuse(v, "carries needs a hand or world extant, and stack needs a hand")
			}
			return nil
		}}, nil); err != nil {
			return err
		}
		if err := reading.all(block, "a carrying lamp", "name", "carries"); err != nil {
			return err
		}
		if slices.ContainsFunc(reading.set.paintLamps, func(x PaintLamp) bool { return x.Name == lamp.Name }) {
			return reading.refuse(block, "duplicate carrying lamp %q", lamp.Name)
		}
		reading.set.paintLamps = append(reading.set.paintLamps, lamp)
	}
	return nil
}

// portals reads the set's list of portals. Each names a thing and gives a
// front or back crossing, or both. It refuses a portal with no crossing
// and a thing named twice.
func (reading reader) portals(key, list *yaml.Node) error {
	if list.Kind != yaml.SequenceNode {
		return reading.refuse(list, "%s takes a list of portals", key.Value)
	}
	for _, block := range list.Content {
		var p Portal
		if err := reading.keys(block, map[string]step{"thing": reading.paintName(&p.Thing), "front": reading.crossing(&p.Front), "back": reading.crossing(&p.Back)}, nil); err != nil {
			return err
		}
		if err := reading.all(block, "a portal", "thing"); err != nil {
			return err
		}
		if p.Front == (Crossing{}) && p.Back == (Crossing{}) {
			return reading.refuse(block, "portal %q has no crossing", p.Thing)
		}
		if slices.ContainsFunc(reading.set.portals, func(x Portal) bool { return x.Thing == p.Thing }) {
			return reading.refuse(block, "duplicate portal %q", p.Thing)
		}
		reading.set.portals = append(reading.set.portals, p)
	}
	return nil
}

// paintName is the step that reads a nonempty text name into a string. It
// refuses anything that is not text or is only blank.
func (reading reader) paintName(into *string) step {
	return func(k, n *yaml.Node) error {
		if n.Tag != "!!str" || strings.TrimSpace(n.Value) == "" {
			return reading.refuse(n, "%s takes a nonempty name", k.Value)
		}
		*into = n.Value
		return nil
	}
}

// paintHand is the step that reads a hand name and stores a pointer to it,
// so that an absent hand stays nil. Whether the job defines the hand is
// checked later, against the job.
func (reading reader) paintHand(into **string) step {
	return func(k, n *yaml.Node) error {
		var name string
		if err := reading.paintName(&name)(k, n); err != nil {
			return err
		}
		*into = &name
		return nil
	}
}

// paintStack is the step that reads a stacking mode, "push" or "replace".
// Push is the default and leaves the value alone.
func (reading reader) paintStack(into *extant.Stacking) step {
	return func(k, n *yaml.Node) error {
		if err := reading.only("push", "replace")(k, n); err != nil {
			return err
		}
		if n.Value == "replace" {
			*into = extant.StackReplace
		}
		return nil
	}
}

// paintAccrue reads a lamp's accrue flag, true or false.
func (reading reader) paintAccrue(into *bool) step {
	return func(k, n *yaml.Node) error {
		if err := reading.only("true", "false")(k, n); err != nil {
			return err
		}
		*into = n.Value == "true"
		return nil
	}
}

// worldKind is the step that reads a world extant, "ray3d" or "voxel",
// and stores a pointer to the kind it names.
func (reading reader) worldKind(into **extant.Kind) step {
	return func(k, n *yaml.Node) error {
		if err := reading.only("ray3d", "voxel")(k, n); err != nil {
			return err
		}
		kind := extant.Ray3D
		if n.Value == "voxel" {
			kind = extant.Voxel
		}
		*into = &kind
		return nil
	}
}

// crossing is the step that reads one side of a portal: the hand, stack
// mode, extant, cone and softness, place, moment and screen that apply to
// a ray crossing it. It refuses a stack without a hand, a softness that
// needs a cone or passes a right angle, and a side that selects no state.
func (reading reader) crossing(c *Crossing) step {
	return func(_, block *yaml.Node) error {
		if err := reading.keys(block, map[string]step{"hand": reading.paintHand(&c.Hand), "stack": reading.paintStack(&c.Stack), "extant": reading.worldKind(&c.Extant), "cone": reading.paintAngle(&c.Cone), "soft": reading.paintAngle(&c.Soft), "place": reading.portalPlace(&c.Place), "moment": func(_, n *yaml.Node) error {
			d, err := time.ParseDuration(n.Value)
			if n.Tag != "!!str" || err != nil {
				return reading.refuse(n, "moment takes a signed time offset with units")
			}
			c.Moment = &d
			return nil
		}, "screen": reading.portalScreen(&c.Screen)}, nil); err != nil {
			return err
		}
		if c.Hand == nil && says(block, "stack") {
			return reading.refuse(block, "portal stack needs a hand")
		}
		if c.Cone+c.Soft > math.Pi/2 || c.Cone == 0 && c.Soft != 0 {
			return reading.refuse(block, "portal softness requires a cone and cannot extend past a right angle")
		}
		if len(block.Content) > 0 && c.Hand == nil && c.Extant == nil && c.Place == nil && c.Moment == nil && c.Screen == nil {
			return reading.refuse(block, "portal crossing selects no state")
		}
		return nil
	}
}

// paintAngle is the step that reads an angle in radians, from zero to a
// right angle. It refuses text that is not a plain number.
func (reading reader) paintAngle(into *float64) step {
	return func(k, n *yaml.Node) error {
		if n.Tag != "!!float" && n.Tag != "!!int" {
			return reading.refuse(n, "%s takes radians", k.Value)
		}
		return reading.number(into, 0, math.Pi/2)(k, n)
	}
}

// portalPlace is the step that reads where a crossing puts a ray: an
// offset in metres and a rotation in degrees, made into a subspace. It
// refuses a place that gives neither.
func (reading reader) portalPlace(into **maths.Subspace) step {
	return func(_, v *yaml.Node) error {
		var at, turn [3]float64
		if err := reading.keys(v, map[string]step{"at": reading.three(&at, -farthest, farthest), "rotation-degrees": reading.three(&turn, -360, 360)}, nil); err != nil {
			return err
		}
		if len(v.Content) == 0 {
			return reading.refuse(v, "place needs at or rotation-degrees")
		}
		*into = &maths.Subspace{Origin: fromMap(at), Orientation: poseOrientation(turn)}
		return nil
	}
}

// portalScreen is the step that reads the screen a crossing draws on: the
// sextants view, a cell size in metres and an optional grain. It stores
// the screen it built.
func (reading reader) portalScreen(into **PortalScreen) step {
	return func(_, v *yaml.Node) error {
		s := new(PortalScreen)
		if err := reading.keys(v, map[string]step{"view": func(k, n *yaml.Node) error {
			if err := reading.only("sextants")(k, n); err != nil {
				return err
			}
			s.View = extant.Sextants
			return nil
		}, "cell": reading.paintLength(&s.Cell, "m"), "grain": func(_, g *yaml.Node) error {
			var width float64
			var grain PortalGrain
			if err := reading.keys(g, map[string]step{"crystal": reading.paintLength(&width, "um"), "seed": func(_, n *yaml.Node) error {
				if n.Tag != "!!int" || n.Decode(&grain.Seed) != nil {
					return reading.refuse(n, "grain seed must be an unsigned integer")
				}
				return nil
			}}, nil); err != nil {
				return err
			}
			var err error
			grain.Crystal, err = crystal.New(width)
			if err != nil {
				return reading.refuse(g, "grain needs a positive crystal size in um")
			}
			s.Grain = &grain
			return nil
		}}, nil); err != nil {
			return err
		}
		if s.View.View() != (s.Cell > 0) {
			return reading.refuse(v, "portal sextants need a cell size in metres and cell needs sextants")
		}
		if s.Grain == nil && !s.View.View() {
			return reading.refuse(v, "portal screen needs a view or grain")
		}
		*into = s
		return nil
	}
}

// paintLength is the step that reads a positive finite length written as
// text with the given unit suffix, such as "0.5m". It refuses a number
// without the unit, one that is not positive, and one that is not finite.
func (reading reader) paintLength(into *float64, unit string) step {
	return func(k, n *yaml.Node) error {
		text, ok := strings.CutSuffix(n.Value, unit)
		val, err := strconv.ParseFloat(text, 64)
		if n.Tag != "!!str" || !ok || err != nil || !(val > 0) || math.IsInf(val, 0) {
			return reading.refuse(n, "%s needs a positive length in %s", k.Value, unit)
		}
		*into = val
		return nil
	}
}
