package catalogue

import (
	"fmt"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
)

// registered is manufactory's registry, made once with no phenology: a
// card asks it for a species by name and never for its season.
var registered = sync.OnceValues(func() (*registry.Registry, error) {
	return registry.Default(nil)
})

// registeredKind is the thing of a family's species the registry builds
// with the options given.
func registeredKind(family, species string, options registry.Options) (manufacture.Kind, error) {
	found, err := registered()
	if err != nil {
		return manufacture.Kind{}, err
	}
	entry, err := found.Find(family, species)
	if err != nil {
		return manufacture.Kind{}, err
	}
	return entry.New(options)
}

// registeredBytes are the bytes of the family's embedded book, which give
// a card named through the registry the identity of what it is made from.
func registeredBytes(category, family string) ([]byte, error) {
	if !registry.InFamily(family) {
		return nil, fmt.Errorf("model %s family %q is not held by the "+
			"registry, so it needs a file", category, family)
	}
	var raw []byte
	var err error
	switch category {
	case "animal":
		_, raw, err = manufacture.EmbeddedAnimalBook(family)
	case "plant":
		_, raw, err = manufacture.EmbeddedPlantBook(family)
	case "alga":
		_, raw, err = manufacture.EmbeddedAlgaBook(family)
	default:
		err = fmt.Errorf("model category %q is not held by the registry", category)
	}
	return raw, err
}

// registryAnimal is an animal card's species, built by the registry with
// the options the card says. A family that takes no seconds or phase
// refuses them.
func registryAnimal(spec animalSpec) (manufacture.Kind, error) {
	options := registry.Options{Pose: spec.Pose}
	if spec.Seconds != nil {
		options.Seconds = *spec.Seconds
	}
	if spec.Phase != nil {
		options.Phase = *spec.Phase
	}
	if spec.Count != nil {
		options.Count = *spec.Count
	}
	if spec.Study != nil {
		options.Study = *spec.Study
	}
	if spec.Representation != nil {
		options.Representation = *spec.Representation
	}
	return registeredKind(spec.Family, spec.Species, options)
}

// registryPlant is a plant card's species, built by the registry at the
// season and representation the card says.
func registryPlant(spec plantSpec) (manufacture.Kind, error) {
	var options registry.Options
	if spec.Season != nil {
		options.Season = *spec.Season
	}
	if spec.Representation != nil {
		options.Representation = *spec.Representation
	}
	return registeredKind(spec.Family, spec.Species, options)
}
