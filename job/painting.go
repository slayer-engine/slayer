package job

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type Painting struct {
	Extant string
	// Cells is the voxel extant's cells: cubes, or cut, where the cast
	// chooses a wedge, pyramid or notch for each cell the surface crosses
	Cells  string
	Hands  []Hand
	Stack  []string
	Screen *Screen
	Lens   []LensRegion
}

type Hand struct {
	Name     string             `yaml:"name" json:"name"`
	Kind     string             `yaml:"kind" json:"kind"`
	Rays     string             `yaml:"rays,omitempty" json:"rays,omitempty"`
	Pigments *Pigments          `yaml:"pigments,omitempty" json:"pigments,omitempty"`
	Profile  map[string]float64 `yaml:"profile,omitempty" json:"profile,omitempty"`
}

type Pigments struct {
	Palette string `yaml:"palette" json:"palette"`
}

type LensRegion struct {
	Min    [2]float64 `yaml:"min" json:"min"`
	Max    [2]float64 `yaml:"max" json:"max"`
	Hand   string     `yaml:"hand,omitempty" json:"hand,omitempty"`
	Stack  string     `yaml:"stack,omitempty" json:"stack,omitempty"`
	Extant string     `yaml:"extant,omitempty" json:"extant,omitempty"`
	Screen *Screen    `yaml:"screen,omitempty" json:"screen,omitempty"`
}

type Screen struct {
	View  string `yaml:"view,omitempty" json:"view,omitempty"`
	Grain *Grain `yaml:"grain,omitempty" json:"grain,omitempty"`
}

type Grain struct {
	Crystal string `yaml:"crystal" json:"crystal"`
	Seed    uint64 `yaml:"seed,omitempty" json:"seed,omitempty"`
}

// Micrometres is the crystal diameter as a number. The crystal is written
// as a count of micrometres with an optional "um" suffix; text that is not
// a number gives zero, which the checks refuse.
func (g Grain) Micrometres() float64 {
	value, _ := strconv.ParseFloat(strings.TrimSuffix(g.Crystal, "um"), 64)
	return value
}

// copyScreen returns a deep copy of a screen, grain included, or nil for
// nil, so a painting handed out cannot change the film it came from.
func copyScreen(s *Screen) *Screen {
	if s == nil {
		return nil
	}
	c := *s
	if c.Grain != nil {
		g := *c.Grain
		c.Grain = &g
	}
	return &c
}

// Painting returns the film's paint settings as a copy: extant (ray3d when
// unset), hands, stack, screen and lens regions. The bool is false when
// the film asks for no painting at all, so the ordinary render runs.
func (made Film) Painting() (Painting, bool) {
	f := made.wire
	p := Painting{Extant: "ray3d", Cells: "cubes", Hands: slices.Clone(f.Hands), Screen: copyScreen(f.Screen), Lens: slices.Clone(f.Lens)}
	if f.Stack != nil {
		p.Stack = slices.Clone(*f.Stack)
	}
	if f.Extant != "" {
		p.Extant = f.Extant
	}
	if f.Cells != "" {
		p.Cells = f.Cells
	}
	for i := range p.Hands {
		h := &p.Hands[i]
		h.Profile = maps.Clone(h.Profile)
		if h.Pigments != nil {
			c := *h.Pigments
			h.Pigments = &c
		}
		if h.Rays == "" {
			h.Rays = "primary"
		}
		if f.Stack == nil {
			p.Stack = append(p.Stack, h.Name)
		}
	}
	for i := range p.Lens {
		r := &p.Lens[i]
		r.Screen = copyScreen(r.Screen)
		if r.Hand != "" && r.Stack == "" {
			r.Stack = "push"
		}
	}
	return p, f.painted()
}

// painted reports whether the film asks for any painting: a hand, the
// voxel extant, a screen or a lens region. An empty film is not painted.
func (f filmWire) painted() bool {
	return len(f.Hands) > 0 || f.Extant == "voxel" || f.Screen != nil || len(f.Lens) > 0
}

// normalizeScreen rewrites the grain crystal in one spelling, a plain
// number of micrometres and "um", so equal grains have equal text.
func normalizeScreen(s *Screen) {
	if s != nil && s.Grain != nil {
		s.Grain.Crystal = strconv.FormatFloat(s.Grain.Micrometres(), 'f', -1, 64) + "um"
	}
}

// normalizePaintingDefaults drops painting fields that only restate a
// default, such as the ray3d extant or an empty hand list, so a film that
// says the default and one that is silent have the same canonical form.
func (wire *document) normalizePaintingDefaults() {
	f := wire.Film
	if f == nil || reflect.ValueOf(*f).IsZero() {
		return
	}
	if f.Extant == "ray3d" {
		f.Extant = ""
	}
	if f.Cells == "cubes" {
		f.Cells = ""
	}
	if len(f.Hands) == 0 {
		f.Hands = nil
		if f.Stack != nil && len(*f.Stack) == 0 {
			f.Stack = nil
		}
	}
	if len(f.Lens) == 0 {
		f.Lens = nil
	}
	if reflect.ValueOf(*f).IsZero() {
		wire.Film = nil
	}
}
