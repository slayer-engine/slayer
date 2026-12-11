package caprica

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/query"
)

const surfaceRoles = query.Primary | query.Shadow | query.Secondary

// payload resolves a declared entity into the data needed for selection and drawing.
func (cat *Catalog) payload(definition scopedEntity) (Payload, error) {
	entity := definition.entity
	p := Payload{Kind: entity.Kind, Scale: entity.Scale, Selector: entity.Selector, Asset: entity.Asset, Roles: surfaceRoles}
	if (entity.Kind == "flock" || entity.Kind == "group") && entity.Selector == "" {
		p.Roles = 0
		return p, nil
	}
	name := entity.Selector
	if name == "" {
		name = definition.key
	}
	p.Selector = name
	switch entity.Kind {
	case "gadget":
		for _, actor := range cat.scene.Things() {
			if actor.Name() != name {
				continue
			}
			recipe, found := cat.scene.Recipe(actor.Recipe())
			if !found || recipe.Kind() != manufacture.GadgetAssemblyKind || actor.Body() != "" {
				return Payload{}, fmt.Errorf("entity %q needs a local gadget assembly", definition.key)
			}
			east, north := actor.At()
			up := actor.Height()
			if at, exact := actor.Position(); exact {
				east, north, up = at.East(), at.North(), at.Up()
			}
			position := maths.V(east, up, -north).Scale(1 / cat.setWorld.Unit())
			p.Position, p.Seed = &position, actor.Seed()
			return p, nil
		}
	case "binary":
		for _, pair := range cat.setWorld.Binaries() {
			if pair.Name() == name {
				_, position, err := pair.Placed(cat.setWorld.Unit())
				p.Position = &position
				p.Roles |= query.Light
				return p, err
			}
		}
	case "planet", "comet", "comet-fragment":
		for _, body := range cat.setWorld.Bodies() {
			if body.Name() != name {
				continue
			}
			template := body.Template()
			comet := template == "hale-bopp" || template == "hyakutake"
			_, generated := body.Generated()
			if (entity.Kind == "planet" && !generated && template != "hot-jupiter") ||
				(entity.Kind != "planet" && !comet) {
				return Payload{}, fmt.Errorf("caprica: entity %q (%s) cannot use body %q with template %q", definition.key, entity.Kind, name, template)
			}
			position := body.Middle()
			if body.Circles() != "" {
				_, orbit, err := cat.setWorld.DropOrbit(body, maths.Vec{})
				if err != nil {
					return Payload{}, err
				}
				p.Orbit = &orbit
				position = orbit.At(0).Origin
			}
			// A core radius alone would not enclose clouds, a coma or a tail.
			p.Position = &position
			return p, nil
		}
	case "ocean", "floor", "footing":
		for _, box := range cat.setWorld.Boxes() {
			if box.Name() != name {
				continue
			}
			unit := 1.0
			center := maths.Vec{}
			if box.Body() != "" {
				p.AttachmentBody = box.Body()
				var err error
				center, err = cat.setWorld.AttachmentBodyCentre(box.Body())
				if err != nil {
					return Payload{}, err
				}
				unit = cat.setWorld.Unit()
			}
			position := center.Add(box.Middle().Scale(1 / unit))
			radius := box.Size().Len() / (2 * unit)
			p.Position, p.Radius = &position, &radius
			if entity.Kind == "ocean" {
				p.Roles |= query.Global
			}
			return p, nil
		}
	case "school", "city", "flyer":
		for _, actor := range cat.scene.Things() {
			if actor.Name() != name {
				continue
			}
			recipe, _ := cat.scene.Recipe(actor.Recipe())
			family := recipe.AnimalFamily()
			if (entity.Kind == "city" && !actor.IsAttachmentCity()) ||
				(entity.Kind == "school" && (family != "fish" || recipe.AnimalSchoolCount() == 0)) ||
				(entity.Kind == "flyer" && (family != "reptile" || recipe.AnimalSpecies() != "hatzegopteryx")) {
				return Payload{}, fmt.Errorf("caprica: entity %q (%s) cannot use actor %q of kind %q and family %q", definition.key, entity.Kind, name, actor.Kind(), family)
			}
			center, err := cat.setWorld.AttachmentBodyCentre(actor.Body())
			if err != nil {
				return Payload{}, err
			}
			east, north := actor.At()
			up := actor.Height()
			if at, exact := actor.Position(); exact {
				east, north, up = at.East(), at.North(), at.Up()
			}
			position := center.Add(maths.V(east, up, -north).Scale(1 / cat.setWorld.Unit()))
			p.Position, p.Seed = &position, actor.Seed()
			p.AttachmentBody = actor.Body()
			p.Species = recipe.AnimalSpecies()
			p.SchoolCount = recipe.AnimalSchoolCount()
			return p, nil
		}
	case "light":
		p.Roles = query.Light
		for _, spot := range cat.setWorld.Spots() {
			if spot.Name() == name {
				position := spot.At()
				p.Position = &position
				return p, nil
			}
		}
		for _, lamp := range cat.setWorld.Lamps() {
			if lamp.Name() == name {
				position := lamp.At()
				p.Position = &position
				return p, nil
			}
		}
	case "aurora-wisp":
		for _, wisp := range cat.setWorld.Wisps() {
			if wisp.Name() == name {
				position := wisp.Middle()
				radius, _ := wisp.Ball()
				p.Position, p.Radius = &position, &radius
				return p, nil
			}
		}
	}
	return Payload{}, fmt.Errorf("caprica: entity %q (%s) cannot resolve scene selector %q", definition.key, entity.Kind, name)
}

// addGenerated checks an authored generator against its parent before adding its entries.
func (cat *Catalog) addGenerated(ctx context.Context, entries []vaults.Entry, parent vaults.ID,
	generator scopedGenerator, version string) ([]vaults.Entry, error) {
	spec := generator.spec
	if version != spec.Version {
		return nil, fmt.Errorf("caprica: cannot run generator %q (%s, %s)", generator.key, spec.Kind, version)
	}
	entities := cat.children[cat.parents[spec.Parent]]
	index := slices.IndexFunc(entities, func(entity scopedEntity) bool { return entity.key == spec.Parent })
	if index < 0 || cat.entityIDs[spec.Parent] != parent || entities[index].entity.Kind != "school" {
		return nil, fmt.Errorf("caprica: generator %q needs an authored school parent", generator.key)
	}
	school, err := cat.payload(entities[index])
	if err != nil {
		return nil, err
	}
	if school.Species == "" || school.Seed != *spec.Seed || school.SchoolCount != int(*spec.Count) {
		return nil, fmt.Errorf("caprica: generator %q does not match the authored school species, seed and count", generator.key)
	}
	base := vaults.GeneratorSeed(cat.scope(parent), generator.key, version) ^ school.Seed
	for index := uint32(1); index <= *spec.Count; index++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// The actual school constructor owns mesh placement. These members
		// identify authored school slots; an individual placement is unknown.
		payload := Payload{Kind: "fish", Selector: school.Selector, Species: school.Species, Seed: noise.Mix(base ^ noise.Mix(uint64(index)+noise.Golden)), RendererSeed: spec.Seed, Roles: surfaceRoles}
		entry, err := payload.Entry(fmt.Sprintf("fish-%03d", index), 0)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// orbitingEntity uses the entity’s selector or key to find the corresponding orbiting body.
func (cat *Catalog) orbitingEntity(key string) bool {
	name := cat.authored[key].Selector
	if name == "" {
		name = key
	}
	return cat.orbitingBody(name)
}

// orbitingBody reports whether the named body circles another body in the scene.
func (cat *Catalog) orbitingBody(name string) bool {
	for _, body := range cat.setWorld.Bodies() {
		if body.Name() == name {
			return body.Circles() != ""
		}
	}
	return false
}

// attachmentDelta follows the placement rule used by set.FramedWorldShot
// and the staging code: body centre plus an offset in world-aligned axes.
func (cat *Catalog) attachmentDelta(name string, from, to time.Duration) (maths.Vec, bool) {
	for _, body := range cat.setWorld.Bodies() {
		if body.Name() != name {
			continue
		}
		if _, flowing := body.Flowing(); flowing {
			return maths.Vec{}, false
		}
		if body.Circles() == "" {
			return maths.Vec{}, true
		}
		_, orbit, err := cat.setWorld.DropOrbit(body, maths.Vec{})
		if err != nil {
			return maths.Vec{}, false
		}
		return orbit.At(to).Origin.Sub(orbit.At(from).Origin), true
	}
	return maths.Vec{}, false
}
