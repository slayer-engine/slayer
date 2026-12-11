package stage

import (
	"fmt"
	"slices"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/trace"
)

type Painting struct {
	World   *thing.World
	Portals []trace.Portal
	Lamps   map[int]film.Carries
}

// ResolvePainting binds the painting a set authors to a staged world. Each
// carrying lamp is matched by name to exactly one staged lamp and wrapped
// to carry its paint state, on a copy of the world. Each portal is matched
// by name to the visible surfaces of one collection and given its hand
// ids. It refuses an unmatched or ambiguous name or an unknown hand.
func ResolvePainting(said set.Set, world *thing.World, hands map[string]trace.HandID) (Painting, error) {
	made := Painting{World: world}
	if !said.HasPainting() {
		return made, nil
	}
	if world == nil {
		return Painting{}, fmt.Errorf("authored painting needs a staged world")
	}
	lamps := said.PaintLamps()
	if len(lamps) > 0 {
		byName := map[string][]int{}
		for i := range world.Lamps {
			if name := world.LampAuthor(i).Name; name != "" {
				byName[name] = append(byName[name], i)
			}
		}
		made.Lamps = make(map[int]film.Carries, len(lamps))
		for _, lamp := range lamps {
			indices := byName[lamp.Name]
			if len(indices) != 1 {
				return Painting{}, fmt.Errorf("carrying lamp %q matched %d staged lamps, need one", lamp.Name, len(indices))
			}
			if _, err := paintHand(lamp.Carries.Hand, hands); err != nil {
				return Painting{}, fmt.Errorf("carrying lamp %q: %w", lamp.Name, err)
			}
			made.Lamps[indices[0]] = lamp.Carries
		}
		staged := *world
		staged.Lamps = slices.Clone(world.Lamps)
		for i, c := range made.Lamps {
			staged.Lamps[i] = film.Carry(world.Lamps[i], c)
		}
		made.World = &staged
	}
	portals := said.Portals()
	if len(portals) == 0 {
		return made, nil
	}
	type surface struct {
		author thing.AuthorRef
		id     trace.SurfaceID
	}
	byName := map[string][]surface{}
	var id trace.SurfaceID
	for _, part := range world.Things {
		if part.Hidden() || part.Shape == nil {
			continue
		}
		id++
		if a, ok := world.AuthorOf(part); ok {
			byName[a.Name] = append(byName[a.Name], surface{a, id})
		}
	}
	for _, p := range portals {
		surfaces := byName[p.Thing]
		if len(surfaces) == 0 {
			return Painting{}, fmt.Errorf("portal %q has no visible staged surface", p.Thing)
		}
		front, err := paintCrossing(p.Front, hands)
		if err != nil {
			return Painting{}, fmt.Errorf("portal %q front: %w", p.Thing, err)
		}
		back, err := paintCrossing(p.Back, hands)
		if err != nil {
			return Painting{}, fmt.Errorf("portal %q back: %w", p.Thing, err)
		}
		for _, part := range surfaces {
			if part.author != surfaces[0].author {
				return Painting{}, fmt.Errorf("portal %q names surfaces from both %s and %s", p.Thing, surfaces[0].author.Collection, part.author.Collection)
			}
			made.Portals = append(made.Portals, trace.Portal{Surface: part.id, Front: front, Back: back})
		}
	}
	return made, nil
}

// paintHand looks up a hand name among the job's hands. A nil name gives
// nil, no hand. A name the job does not define is refused.
func paintHand(name *string, hands map[string]trace.HandID) (*trace.HandID, error) {
	if name == nil {
		return nil, nil
	}
	id := hands[*name]
	if id == 0 {
		return nil, fmt.Errorf("unknown job hand %q", *name)
	}
	return &id, nil
}

// paintCrossing turns one authored side of a portal into the tracer's
// crossing, with the hand resolved to its id and the screen and grain
// copied over. It refuses a hand the job does not define.
func paintCrossing(c set.Crossing, hands map[string]trace.HandID) (trace.Crossing, error) {
	id, err := paintHand(c.Hand, hands)
	if err != nil {
		return trace.Crossing{}, err
	}
	out := trace.Crossing{Cone: c.Cone, Soft: c.Soft, Hand: id, Stack: c.Stack, Extant: c.Extant, Place: c.Place, Moment: c.Moment}
	if s := c.Screen; s != nil {
		out.Screen = &trace.ScreenSpec{View: s.View, Cell: s.Cell}
		if g := s.Grain; g != nil {
			out.Screen.Grain = &trace.GrainSpec{Crystal: g.Crystal, Seed: g.Seed}
		}
	}
	return out, nil
}
