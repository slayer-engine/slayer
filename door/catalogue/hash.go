package catalogue

import (
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture"
)

// The names of the hash verb's flags.
const (
	seedsFlag = "seeds"
	matchFlag = "match"
	skipFlag  = "skip"
	booksFlag = "books"
)

// defaultSeed is the one seed hashed when --seeds is not given.
const defaultSeed = 1

// hashing is one run of the hash verb: where its lines go, the seeds, the
// patterns that choose kinds, and the shapes it could only box.
type hashing struct {
	out   io.Writer
	seeds []uint64
	keep  *regexp.Regexp
	drop  *regexp.Regexp
	boxed manufacture.Boxed
}

// HashKinds prints the lines the flags ask for.
func HashKinds(call Call) error {
	run, err := newHashing(call)
	if err != nil {
		return err
	}
	if call.On(booksFlag) {
		run.books()
	} else {
		run.kinds()
	}
	for _, name := range slices.Sorted(maps.Keys(run.boxed)) {
		fmt.Fprintf(os.Stderr, "boxed only: %s x%d\n", name,
			run.boxed[name])
	}
	return nil
}

// newHashing reads the seeds and the patterns from the call.
func newHashing(call Call) (*hashing, error) {
	run := &hashing{out: call.Out(), boxed: manufacture.Boxed{}}
	var err error
	if run.seeds, err = seedsOf(call); err != nil {
		return nil, err
	}
	if run.keep, err = patternOf(call, matchFlag); err != nil {
		return nil, err
	}
	run.drop, err = patternOf(call, skipFlag)
	return run, err
}

// seedsOf is the seeds the call names, or the default one.
func seedsOf(call Call) ([]uint64, error) {
	if !call.Given(seedsFlag) {
		return []uint64{defaultSeed}, nil
	}
	var numbers []uint64
	for _, word := range call.List(seedsFlag) {
		seed, err := strconv.ParseUint(word, 10, 64)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, seed)
	}
	if len(numbers) == 0 {
		return nil, fmt.Errorf("--%s needs at least one seed", seedsFlag)
	}
	return numbers, nil
}

// patternOf is the pattern a flag names, or nil when it is not given.
func patternOf(call Call, name string) (*regexp.Regexp, error) {
	if call.Value(name) == "" {
		return nil, nil
	}
	return regexp.Compile(call.Value(name))
}

// wanted is whether the pattern to keep, if there is one, finds the label.
func (run *hashing) wanted(label string) bool {
	return run.keep == nil || run.keep.MatchString(label)
}

// kinds prints a line for every registered kind and seed.
func (run *hashing) kinds() {
	for _, name := range manufacture.KindNames() {
		dropped := run.drop != nil && run.drop.MatchString(name)
		if !run.wanted(name) || dropped {
			continue
		}
		for _, seed := range run.seeds {
			fmt.Fprintf(run.out, "%s\t%d\t%s\n", name, seed,
				run.kindsLine(name, seed))
		}
	}
}

// kindsLine is the answer for one registered kind and seed.
func (run *hashing) kindsLine(name string, seed uint64) string {
	row, err := manufacture.KindNamed(name)
	if err != nil {
		return "unknown " + err.Error()
	}
	return manufacture.Line(row, seed, run.boxed)
}

// bookLine is the answer for one kind a book made, or why it did not.
func (run *hashing) bookLine(row manufacture.Kind, err error,
	seed uint64) string {
	if err != nil {
		return "refused " + err.Error()
	}
	return manufacture.Line(row, seed, run.boxed)
}

// text points at a string.
func text(value string) *string { return &value }

// speciesPattern finds a species in an authored book: a row headed by
// "- kind: name", or a name one level under a top-level "species:".
var speciesPattern = regexp.MustCompile(
	`(?m)^  - kind: (\S+)|^  ([a-z][a-z0-9-]*):\s*$`)

// namedIn is the species a family's embedded book names, in file order,
// once each.
func namedIn(raw []byte) []string {
	var names []string
	seen := map[string]bool{}
	for _, found := range speciesPattern.FindAllStringSubmatch(
		string(raw), -1) {
		name := found[1] + found[2]
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

// poseOptions is an option set for each pose, with no species yet.
func poseOptions(poses ...string) []manufacture.AnimalOptions {
	var all []manufacture.AnimalOptions
	for _, pose := range poses {
		all = append(all, manufacture.AnimalOptions{Pose: text(pose)})
	}
	return all
}

// studyOptions is an option set for each study, with no species yet.
func studyOptions(studies ...string) []manufacture.AnimalOptions {
	var all []manufacture.AnimalOptions
	for _, study := range studies {
		all = append(all, manufacture.AnimalOptions{Study: text(study)})
	}
	return all
}

// pinnipedOptions is every pose with every representation, then each study.
func pinnipedOptions() []manufacture.AnimalOptions {
	var all []manufacture.AnimalOptions
	for _, pose := range []string{"", "hauled", "swimming", "lying",
		"hauled-out"} {
		for _, rep := range []string{"", "bones", "volumes"} {
			one := manufacture.AnimalOptions{}
			if pose != "" {
				one.Pose = text(pose)
			}
			if rep != "" {
				one.Representation = text(rep)
			}
			all = append(all, one)
		}
	}
	return append(all, studyOptions("bay", "detailed-wet",
		"detailed-dry")...)
}

// whaleOptions is the plain whale, two poses, and the bones.
func whaleOptions() []manufacture.AnimalOptions {
	return []manufacture.AnimalOptions{{}, {Pose: text("swim")},
		{Pose: text("spy-hop")}, {Representation: text("bones")}}
}

// optionSets are the option sets worth asking of a family, by name. A
// family not named is asked once, with none.
var optionSets = map[string]func() []manufacture.AnimalOptions{
	"fish": func() []manufacture.AnimalOptions {
		return append([]manufacture.AnimalOptions{{}},
			poseOptions("glide", "bones")...)
	},
	"bird": func() []manufacture.AnimalOptions {
		return poseOptions("standing", "gliding", "bones", "outlined")
	},
	"pinniped": pinnipedOptions,
	"whale":    whaleOptions,
	"reptile": func() []manufacture.AnimalOptions {
		return append([]manufacture.AnimalOptions{{}},
			studyOptions("baseline", "continuous", "study", "composite",
				"cage", "density", "soaring", "detailed", "detailed-plain",
				"detailed-silver")...)
	},
}

// optionsOf is every option set worth asking of a family.
func optionsOf(family string) []manufacture.AnimalOptions {
	if more, ok := optionSets[family]; ok {
		return more()
	}
	return []manufacture.AnimalOptions{{}}
}

// animalFamilies are the animal books by name.
var animalFamilies = []string{"fish", "bird", "pinniped", "theropod", "squid",
	"whale", "reptile", "snake", "sauropod"}

// plantFamilies are the plant books by name.
var plantFamilies = []string{"seasonal", "conifer", "fern", "cactus"}

// books prints every species of every animal and plant book at each seed.
func (run *hashing) books() {
	for _, family := range animalFamilies {
		run.animalFamily(family)
	}
	for _, family := range plantFamilies {
		run.plantFamily(family)
	}
}

// animalFamily prints every species of one animal book, with every option
// set worth asking of it.
func (run *hashing) animalFamily(family string) {
	file, raw, err := manufacture.EmbeddedAnimalBook(family)
	if err != nil {
		fmt.Fprintln(run.out, "animal", family, "refused", err)
		return
	}
	book, err := manufacture.ReadAnimalBook(family, file, raw)
	if err != nil {
		fmt.Fprintln(run.out, "animal", family, "refused", err)
		return
	}
	for _, name := range namedIn(raw) {
		for _, options := range optionsOf(family) {
			options.Species = name
			label := fmt.Sprintf("animal/%s/%s/%s", family, name,
				describe(options))
			if !run.wanted(label) {
				continue
			}
			for _, seed := range run.seeds {
				row, err := book.New(options)
				fmt.Fprintf(run.out, "%s\t%d\t%s\n", label, seed,
					run.bookLine(row, err, seed))
			}
		}
	}
}

// plantFamily prints every species of one plant book. A conifer is also
// asked as a shoot.
func (run *hashing) plantFamily(family string) {
	file, raw, err := manufacture.EmbeddedPlantBook(family)
	if err != nil {
		fmt.Fprintln(run.out, "plant", family, "refused", err)
		return
	}
	book, err := manufacture.ReadPlantBook(family, file, raw)
	if err != nil {
		fmt.Fprintln(run.out, "plant", family, "refused", err)
		return
	}
	for _, name := range book.Species() {
		label := fmt.Sprintf("plant/%s/%s", family, name)
		if !run.wanted(label) {
			continue
		}
		for _, seed := range run.seeds {
			run.plantSpecies(book, family, name, label, seed)
		}
	}
}

// plantSpecies prints the line of one species at one seed, and for a
// conifer the line of its shoot.
func (run *hashing) plantSpecies(book *manufacture.PlantBook, family,
	name, label string, seed uint64) {
	row, err := book.New(manufacture.PlantOptions{Species: name})
	fmt.Fprintf(run.out, "%s\t%d\t%s\n", label, seed,
		run.bookLine(row, err, seed))
	if family != "conifer" {
		return
	}
	row, err = book.New(manufacture.PlantOptions{
		Species: name, Representation: text("shoot")})
	fmt.Fprintf(run.out, "%s/shoot\t%d\t%s\n", label, seed,
		run.bookLine(row, err, seed))
}

// describe names an option set.
func describe(options manufacture.AnimalOptions) string {
	var parts []string
	for key, value := range map[string]*string{"pose": options.Pose,
		"representation": options.Representation, "study": options.Study} {
		if value != nil {
			parts = append(parts, key+"="+*value)
		}
	}
	slices.Sort(parts)
	return strings.Join(parts, ",")
}
