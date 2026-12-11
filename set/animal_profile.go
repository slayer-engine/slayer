package set

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/slayer-engine/manufactory/manufacture"
	yaml "gopkg.in/yaml.v3"
)

// profileFile snapshots a bounded book relative to the set that names it.
func (reading reader) profileFile(file string) (string, []byte, error) {
	if reading.profileAsset != nil {
		path, data, err := reading.profileAsset(file)
		if err != nil {
			return "", nil, fmt.Errorf("%s: profile: %w", reading.file, err)
		}
		if len(data) > 1<<20 {
			return "", nil, fmt.Errorf("%s: profile exceeds 1 MiB", path)
		}
		return path, data, nil
	}
	path, inAssets, err := assetsFile(file)
	if err != nil {
		return "", nil, fmt.Errorf("%s: profile: %w", reading.file, err)
	}
	if !inAssets {
		path = file
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(reading.file), path)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", nil, fmt.Errorf("%s: profile: %w", reading.file, err)
	}
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	closeErr := f.Close()
	if err != nil {
		return "", nil, fmt.Errorf("%s: profile: %w", path, err)
	}
	if closeErr != nil {
		return "", nil, fmt.Errorf("%s: profile: %w", path, closeErr)
	}
	if len(raw) > 1<<20 {
		return "", nil, fmt.Errorf("%s: profile exceeds 1 MiB", path)
	}
	return path, raw, nil
}

// animalRecipe selects a checked species without using its name as behavior.
func (reading reader) animalRecipe(name, block *yaml.Node) error {
	var family, file, species, pose, representation, study string
	var count int
	var clip manufacture.BioformClipSpec
	var seconds, phase float64
	if err := reading.keys(block, map[string]step{
		"pose-clip": reading.poseClip(&clip),
		"animal": reading.block(map[string]step{
			"family": reading.word(&family, animalFamilies...),
			"file":   reading.text(&file), "species": reading.text(&species),
			"pose":           reading.word(&pose, parameterNamed(animalParameters, "pose").Words...),
			"count":          reading.declaredInteger(&count, parameterNamed(animalParameters, "count")),
			"representation": reading.word(&representation, parameterNamed(animalParameters, "representation").Words...),
			"study": func(name, value *yaml.Node) error {
				if value.Kind != yaml.ScalarNode || value.Tag != "!!str" {
					return reading.refuse(value, "%s takes a study name", name.Value)
				}
				return reading.text(&study)(name, value)
			},
			"phase": func(name, value *yaml.Node) error {
				if value.Kind != yaml.ScalarNode || (value.Tag != "!!int" && value.Tag != "!!float") {
					return reading.refuse(value, "%s takes a number", name.Value)
				}
				limit := parameterNamed(animalParameters, "phase")
				return reading.number(&phase, limit.Least, limit.Most)(name, value)
			},
			"seconds": func(name, value *yaml.Node) error {
				if value.Kind != yaml.ScalarNode || (value.Tag != "!!int" && value.Tag != "!!float") {
					return reading.refuse(value, "%s takes a number", name.Value)
				}
				limit := parameterNamed(animalParameters, "seconds")
				return reading.number(&seconds, limit.Least, limit.Most)(name, value)
			},
		}),
	}, nil); err != nil {
		return err
	}
	if err := reading.all(block, "an animal recipe", "animal"); err != nil {
		return err
	}
	if family == "" || species == "" {
		return fmt.Errorf("%s: animal recipe %s needs family and species, "+
			"and a file only for a book of its own", reading.file, name.Value)
	}
	spec := valueNode(block, "animal")
	hasClip := says(block, "pose-clip")
	if hasClip && (family != "whale" || says(spec, "pose") || representation == "bones") {
		return reading.refuse(block, "an animal pose clip needs whale skin and no built-in pose")
	}
	options := manufacture.AnimalOptions{Species: species}
	if says(spec, "pose") {
		options.Pose = &pose
	}
	if says(spec, "count") {
		options.Count = &count
	}
	if says(spec, "seconds") {
		options.Seconds = &seconds
	}
	if says(spec, "phase") {
		options.Phase = &phase
	}
	if says(spec, "representation") {
		options.Representation = &representation
	}
	if says(spec, "study") {
		options.Study = &study
	}
	source, row, err := reading.animalFrom(spec, family, file, options)
	if err != nil {
		return err
	}
	if hasClip {
		row, err = manufacture.WithBioformClip(row, clip)
		if err != nil {
			return reading.refuse(block, "%v", err)
		}
	}
	profilePath := source.path
	if source.builtin != "" {
		profilePath = ""
	}
	reading.set.recipes[name.Value] = Recipe{kind: "animal-profile", profileFamily: family, profileSpecies: species, animalSchoolCount: count,
		profileKind: &row, profileDigest: sha256.Sum256(source.raw), profilePath: profilePath, profileBuiltin: source.builtin,
		poseClip: hasClip}
	return nil
}

// profileSource is the book a recipe's thing came from: where it is, its
// bytes for the recipe's identity, and the built-in book's name if it is.
type profileSource struct {
	path, builtin string
	raw           []byte
}

// animalFrom builds the animal a recipe names. With no file it asks the
// registry, and the book's bytes only give the recipe its identity. With
// a file it reads that book, which manufactory's own books may not be
// for a family the registry holds.
func (reading reader) animalFrom(spec *yaml.Node, family, file string,
	options manufacture.AnimalOptions) (profileSource, manufacture.Kind, error) {
	if !bookKept(family, file) {
		return profileSource{}, manufacture.Kind{}, reading.refuseManufactoryBook(spec, family, file)
	}
	var source profileSource
	var err error
	if file == "" {
		source.builtin = "animal:" + family
		source.path, source.raw, err = manufacture.EmbeddedAnimalBook(family)
	} else {
		source.path, source.raw, err = reading.profileFile(file)
	}
	if err != nil {
		return source, manufacture.Kind{}, err
	}
	if file == "" {
		row, err := reading.registeredAnimal(family, options)
		return source, row, err
	}
	book, err := manufacture.ReadAnimalBook(family, source.path, source.raw)
	if err != nil {
		return source, manufacture.Kind{}, err
	}
	row, err := book.New(options)
	if err != nil {
		return source, row, fmt.Errorf("%s: %w", source.path, err)
	}
	return source, row, nil
}

// registeredAnimal asks the registry for the animal of a family and
// species with the options a recipe says.
func (reading reader) registeredAnimal(family string, options manufacture.AnimalOptions) (manufacture.Kind, error) {
	row, err := registeredKind(family, options.Species, registryOptions(options))
	if err != nil {
		return manufacture.Kind{}, fmt.Errorf("%s: %w", reading.file, err)
	}
	return row, nil
}
