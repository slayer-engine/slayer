package set

import (
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	yaml "gopkg.in/yaml.v3"
)

// registered is manufactory's registry, made once with no phenology: a
// set asks it for things by name and never for their seasons.
var registered = sync.OnceValues(func() (*registry.Registry, error) {
	return registry.Default(nil)
})

// bookKept says whether a recipe may name a book file for the family:
// not when the registry holds the family and the file is manufactory's.
func bookKept(family, file string) bool {
	return !registry.InFamily(family) || !registry.IsBookPath(file)
}

// refuseManufactoryBook is the refusal of a scene that names one of
// manufactory's books for a family the registry holds.
func (reading reader) refuseManufactoryBook(at *yaml.Node, family, file string) error {
	return reading.refuse(at, "%s names manufactory's book %q: say the %s's "+
		"species and no file, and the registry builds it", reading.file,
		file, family)
}

// nameOrFile checks a recipe of an assembly or engine says its name, for
// the registry to build, or a file of its own, and not both or neither.
// A file that is manufactory's own is refused: the recipe says a name.
func (reading reader) nameOrFile(at *yaml.Node, what, file, name string) error {
	switch {
	case file != "" && name != "":
		return reading.refuse(at, "%s says a name and a file: say one", what)
	case file == "" && name == "":
		return reading.refuse(at, "%s needs a name, or a file of its own", what)
	case file != "" && registry.IsBookPath(file):
		return reading.refuse(at, "%s names manufactory's file %q: say its "+
			"name and the registry builds it", what, file)
	}
	return nil
}

// registeredKind is the thing of a family's species the registry builds
// with the options given.
func registeredKind(family, species string, options registry.Options) (manufacture.Kind, error) {
	entry, err := registeredEntry(family, species)
	if err != nil {
		return manufacture.Kind{}, err
	}
	return entry.New(options)
}

// registeredEntry is the registry's entry of a family's species.
func registeredEntry(family, species string) (*registry.Entry, error) {
	found, err := registered()
	if err != nil {
		return nil, err
	}
	return found.Find(family, species)
}

// registryOptions is what an animal recipe says, as the registry takes
// it. A family that takes no seconds or phase refuses them.
func registryOptions(options manufacture.AnimalOptions) registry.Options {
	return registry.Options{Pose: derefer(options.Pose),
		Count: derefer(options.Count), Study: derefer(options.Study),
		Representation: derefer(options.Representation),
		Seconds:        derefer(options.Seconds), Phase: derefer(options.Phase)}
}

// derefer is the value a pointer holds, or the zero value for none.
func derefer[Value any](pointer *Value) Value {
	var none Value
	if pointer == nil {
		return none
	}
	return *pointer
}
