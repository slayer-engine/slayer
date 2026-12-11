package set

import (
	"crypto/sha256"
	"path/filepath"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	yaml "gopkg.in/yaml.v3"
)

// engineRecipe reads a V-engine, by the name the registry knows it by or
// by a profile of its own, and optional bank or cylinder component
// selection.
func (reading reader) engineRecipe(name, block *yaml.Node) error {
	var file, named, nameOfPart, bank string
	var cylinder int
	if err := reading.keys(block, map[string]step{
		"engine": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"file":      reading.text(&file),
				"name":      reading.text(&named),
				"component": reading.text(&nameOfPart),
				"bank":      reading.word(&bank, "left", "right"),
				"cylinder":  reading.integer(&cylinder, 1, 8),
			}, nil); err != nil {
				return err
			}
			return reading.nameOrFile(value, "an engine", file, named)
		},
	}, nil); err != nil {
		return err
	}
	if named != "" {
		return reading.registeredEngine(name, block, named,
			registry.Options{Component: nameOfPart, Bank: bank,
				Cylinder: cylinder})
	}
	source, raw, err := reading.profileFile(file)
	if err != nil {
		return err
	}
	file = source
	spec, err := manufacture.ReadVEngineDisplay(file, raw)
	if err != nil {
		return err
	}
	var row manufacture.Kind
	if nameOfPart != "" {
		row, _, err = manufacture.VEngineComponent(spec, nameOfPart, bank, cylinder)
	} else {
		if bank != "" || cylinder != 0 {
			return reading.refuse(block, "bank and cylinder require an engine component")
		}
		row, err = manufacture.VEngineDisplay(spec)
	}
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: manufacture.VEngineDisplayKind, profileKind: &row,
		profilePath: source, profileDigest: sha256.Sum256(raw)}
	return nil
}

// registeredEngine is an engine recipe the registry builds. Its identity
// is the profile the registry built it from.
func (reading reader) registeredEngine(name, block *yaml.Node, engine string,
	options registry.Options) error {
	found, err := registered()
	if err != nil {
		return err
	}
	entry, err := found.FindEngine(engine)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	row, err := entry.New(options)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	source, err := entry.Source(options)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: manufacture.VEngineDisplayKind,
		profileKind: &row, profileBuiltin: source.Label,
		profileDigest: sha256.Sum256(source.Raw)}
	return nil
}

// j58DisplayRecipe reads the J58 display parameters and optional component.
func (reading reader) j58DisplayRecipe(name, block *yaml.Node) error {
	var kind, component string
	var spec manufacture.J58BypassSpec
	if err := reading.keys(block, map[string]step{
		"j58-display": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"kind":              reading.word(&kind, "j58", "j58-test-stand"),
				"component":         reading.text(&component),
				"bypass-diameter-m": reading.number(&spec.DiameterM, 0, 2),
				"envelope-m":        reading.number(&spec.EnvelopeM, 0, 5),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a J58 display", "kind", "bypass-diameter-m", "envelope-m")
		},
	}, nil); err != nil {
		return err
	}
	var row manufacture.Kind
	var err error
	switch {
	case component == "":
		row, err = manufacture.J58Display(kind, spec)
	case kind == "j58":
		row, err = manufacture.J58Component(component, spec)
	default:
		return reading.refuse(block, "component requires kind j58")
	}
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: kind, profileKind: &row}
	return nil
}

// jetDisplayRecipe resolves a registered jet display view and its afterburner option.
func (reading reader) jetDisplayRecipe(name, block *yaml.Node) error {
	var kind, view string
	var afterburner bool
	if err := reading.keys(block, map[string]step{
		"jet-display": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"kind":        reading.text(&kind),
				"component":   reading.text(&view),
				"afterburner": reading.boolean(&afterburner),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a jet display", "kind")
		},
	}, nil); err != nil {
		return err
	}
	row, err := manufacture.JetDisplayEffect(kind, view, afterburner)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: kind, profileKind: &row}
	return nil
}

// gadgetEngineRecipe resolves a registered engine and the requested display view.
func (reading reader) gadgetEngineRecipe(name, block *yaml.Node) error {
	var kind, view string
	if err := reading.keys(block, map[string]step{
		"gadget-engine": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"kind":      reading.text(&kind),
				"component": reading.text(&view),
			}, nil); err != nil {
				return err
			}
			return reading.all(value, "a gadget engine", "kind")
		},
	}, nil); err != nil {
		return err
	}
	row, err := manufacture.EngineGadgetDisplay(kind, view)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: kind, profileKind: &row}
	return nil
}

// gadgetAssemblyRecipe loads an assembly, by the name the registry knows
// it by or by a profile of its own, or selects one component from it.
func (reading reader) gadgetAssemblyRecipe(name, block *yaml.Node) error {
	var file, named, component string
	if err := reading.keys(block, map[string]step{
		"gadget-assembly": func(_, value *yaml.Node) error {
			if err := reading.keys(value, map[string]step{
				"file":      reading.text(&file),
				"name":      reading.text(&named),
				"component": reading.text(&component),
			}, nil); err != nil {
				return err
			}
			return reading.nameOrFile(value, "a gadget assembly", file, named)
		},
	}, nil); err != nil {
		return err
	}
	if named != "" {
		return reading.registeredAssembly(name, block, named, component)
	}
	source, raw, err := reading.profileFile(file)
	if err != nil {
		return err
	}
	var dependencies []profileDependency
	row, err := manufacture.ReadGadgetAssemblyWithLibraries(source, raw, component, func(relative string) ([]byte, error) {
		name := filepath.Join(filepath.Dir(file), filepath.FromSlash(relative))
		library, data, err := reading.profileFile(name)
		if err == nil {
			dependencies = append(dependencies, profileDependency{path: library, digest: sha256.Sum256(data)})
		}
		return data, err
	})
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: manufacture.GadgetAssemblyKind, profileKind: &row,
		profilePath: source, profileDigest: sha256.Sum256(raw), profileDependencies: dependencies}
	return nil
}

// registeredAssembly is a gadget assembly recipe the registry builds.
// Its identity is the profile and the libraries the registry read.
func (reading reader) registeredAssembly(name, block *yaml.Node, assembly,
	component string) error {
	found, err := registered()
	if err != nil {
		return err
	}
	entry, err := found.FindAssembly(assembly)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	options := registry.Options{Component: component}
	row, err := entry.New(options)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	source, err := entry.Source(options)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	recipe := Recipe{kind: manufacture.GadgetAssemblyKind, profileKind: &row,
		profileBuiltin: source.Label, profileDigest: sha256.Sum256(source.Raw)}
	for _, library := range source.Libraries {
		recipe.profileDependencies = append(recipe.profileDependencies,
			profileDependency{path: library.Label, digest: sha256.Sum256(library.Raw)})
	}
	reading.set.recipes[name.Value] = recipe
	return nil
}
