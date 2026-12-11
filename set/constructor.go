package set

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture"
)

// The types a Parameter says it has.
const (
	wordType    = "word"
	integerType = "integer"
	numberType  = "number"
	textType    = "text"
)

// The widest the options of an animal recipe may be. A count of animals
// is whole, and a time or a phase is a number either side of nought.
const (
	mostAnimalCount = 5000   // defined: the largest school an animal recipe asks for
	mostAnimalTime  = 100000 // defined: the largest seconds or phase, either side of nought
)

// animalFamilies are the families an animal recipe names, each with an
// embedded profile book.
var animalFamilies = []string{"fish", "bird", "theropod", "pinniped",
	"squid", "whale", "reptile", "snake", "sauropod"}

// plantFamilies are the families a plant recipe names, each with an
// embedded profile book.
var plantFamilies = []string{"seasonal", "conifer", "fern", "cactus"}

// Parameter is one option a recipe takes: what a set may say of it, and
// what the reader checks it against. The reader builds its checks from the
// same values, so the declaration and the check cannot differ.
type Parameter struct {
	Name string
	// Type is word, integer, number or text.
	Type string
	// Default is what the option is when a set does not say it.
	Default string
	// Least and Most bound an integer or a number.
	Least, Most float64
	// Words are the words a word may be.
	Words []string
	// Beside is whether the option sits next to the species block of its
	// recipe and not inside it.
	Beside bool
}

// Range is the values the parameter allows, as one piece of text.
func (parameter Parameter) Range() string {
	switch parameter.Type {
	case wordType:
		return strings.Join(parameter.Words, "|")
	case textType:
		return textType
	}
	return plainNumber(parameter.Least) + ".." + plainNumber(parameter.Most)
}

// plainNumber is a float as plainly as it can be written.
func plainNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// animalPoses are every pose any animal family takes; a family refuses
// the ones that are not its own.
var animalPoses = []string{"swim", "glide", "bones", "standing", "gliding",
	"outline", "hauled", "hauled-out", "lying", "swimming", "spy-hop"}

// familyOwn is the default of an option whose default is the family's.
const familyOwn = "the family's own"

// animalParameters are the options of an animal recipe's animal block.
var animalParameters = []Parameter{
	{Name: "pose", Type: wordType, Default: familyOwn, Words: animalPoses},
	{Name: "count", Type: integerType, Default: "0", Most: mostAnimalCount},
	{Name: "representation", Type: wordType, Default: familyOwn,
		Words: []string{"skin", "bones", "volumes"}},
	{Name: "study", Type: textType, Default: "none"},
	{Name: "phase", Type: numberType, Default: "0",
		Least: -mostAnimalTime, Most: mostAnimalTime},
	{Name: "seconds", Type: numberType, Default: "0",
		Least: -mostAnimalTime, Most: mostAnimalTime},
}

// plantParameters are the options of a plant recipe: season and bloom
// sit beside the plant block, representation inside it. A season is one
// the manufactory names, a leaf stage of a tree drawn by stage, or
// by-date, worked from the scene's date and place. A bloom is a stage of
// a tree that flowers.
var plantParameters = []Parameter{
	{Name: "season", Type: wordType, Default: "the plant's own",
		Words: slices.Concat(manufacture.SeasonNames(),
			manufacture.LeafStageNames(), []string{byDate}), Beside: true},
	{Name: "bloom", Type: wordType, Default: manufacture.BloomNone,
		Words: manufacture.BloomStageNames(), Beside: true},
	{Name: "representation", Type: wordType, Default: "whole plant",
		Words: []string{"shoot"}},
}

// seedParameter is the seed a placement of any kind takes.
var seedParameter = Parameter{Name: "seed", Type: integerType,
	Default: "1", Most: mostSeed}

// parameterNamed is the parameter of that name in a table.
func parameterNamed(table []Parameter, name string) Parameter {
	at := slices.IndexFunc(table, func(each Parameter) bool {
		return each.Name == name
	})
	return table[at]
}

// declaredInteger is a step that reads the integer parameter into target,
// within the range the parameter declares.
func (reading reader) declaredInteger(target *int, parameter Parameter) step {
	return reading.integer(target, int64(parameter.Least),
		int64(parameter.Most))
}

// Constructor is how a set places one kind: the recipe block that makes
// it, and the options that block takes.
type Constructor struct {
	// Kind is the name the manufactory gives the kind.
	Kind string
	// Params are the options the recipe takes, in the order a page lists
	// them. A kind with no recipe block of its own takes none.
	Params []Parameter
	block  string
	family string
}

// ConstructorOf is the constructor of a kind. A kind that a family's
// embedded book names as a species is placed through that family's
// recipe; any other is placed by its name.
func ConstructorOf(kind string) Constructor {
	for _, family := range animalFamilies {
		if animalSpecies(family, kind) {
			return Constructor{Kind: kind, Params: animalParameters,
				block: "animal", family: family}
		}
	}
	for _, family := range plantFamilies {
		source, err := stockPlantBooks[family]()
		if err == nil && source.book.HasSpecies(kind) {
			return Constructor{Kind: kind, Params: plantParameters,
				block: "plant", family: family}
		}
	}
	return Constructor{Kind: kind}
}

// animalSpecies is whether the family's embedded book makes the species.
func animalSpecies(family, species string) bool {
	name, raw, err := manufacture.EmbeddedAnimalBook(family)
	if err != nil {
		return false
	}
	book, err := manufacture.ReadAnimalBook(family, name, raw)
	if err != nil {
		return false
	}
	_, err = book.New(manufacture.AnimalOptions{Species: species})
	return err == nil
}

// Parameters are the options a placement of the kind takes: its seed,
// then the recipe's.
func (constructor Constructor) Parameters() []Parameter {
	return append([]Parameter{seedParameter}, constructor.Params...)
}

// Option is one option a set says of a recipe, as written.
type Option struct{ Name, Value string }

// optionName is what a name of an option must look like to be written.
var optionName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// plainWord is a word YAML reads as text without quotes.
var plainWord = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)

// reservedWords are the plain words YAML reads as something else.
var reservedWords = []string{"true", "false", "yes", "no", "on", "off",
	"null", "y", "n"}

// scalar is a value as YAML text that reads back as it was given: a
// number as it is, a plain word as it is, anything else quoted.
func scalar(value string) string {
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return value
	}
	if plainWord.MatchString(value) &&
		!slices.Contains(reservedWords, strings.ToLower(value)) {
		return value
	}
	return strconv.Quote(value)
}

// flow is the options as a YAML flow mapping's inside, "a: 1, b: x".
func flow(options []Option) string {
	said := make([]string, 0, len(options))
	for _, option := range options {
		said = append(said, option.Name+": "+scalar(option.Value))
	}
	return strings.Join(said, ", ")
}

// whatIfScene is a set that places one thing: %[1]s is the kind's name,
// %[2]s the recipes block, empty or whole lines, %[3]s the seed, %[4]s the
// word that says what is placed, and %[5]s any more keys of the placement.
const whatIfScene = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: %[1]s
  setting: space
  light: none
  film: {width: 8, height: 8, rays: 1}
  cameras:
    far: {location: {at: [0, -20, 2]}, orientation: {look_at: [0, 0, 2]}}
%[2]s  set:
    things:
      %[1]s: {%[4]s, seed: %[3]s, complexity: quick, east: 0, north: 0, height: {value: 0, unit: m}%[5]s}
  world: {unit: 1}
`

// Stanza is the set that places the kind with these options and this seed,
// as text. A seed of nothing is one. Nothing is checked here; Place reads
// what this says.
func (constructor Constructor) Stanza(seed string, options []Option) (string,
	error) {
	for _, option := range options {
		if !optionName.MatchString(option.Name) {
			return "", fmt.Errorf("%q is not a name an option has", option.Name)
		}
	}
	if seed == "" {
		seed = seedParameter.Default
	}
	inside, beside := []Option{}, []Option{}
	for _, option := range options {
		if constructor.block == "" || constructor.beside(option.Name) {
			beside = append(beside, option)
			continue
		}
		inside = append(inside, option)
	}
	recipes, placed, more := constructor.placement(inside, beside)
	return fmt.Sprintf(whatIfScene, constructor.Kind, recipes, scalar(seed),
		placed, more), nil
}

// beside is whether the named option sits next to the species block.
func (constructor Constructor) beside(name string) bool {
	for _, parameter := range constructor.Params {
		if parameter.Name == name {
			return parameter.Beside
		}
	}
	return false
}

// placement is the three pieces of a placement of the constructor, for
// whatIfScene: the recipes block, the word that says what is placed, and
// the options the placement says itself. A kind with no recipe block is
// placed by its name and says its options on the placement.
func (constructor Constructor) placement(inside, beside []Option) (string,
	string, string) {
	if constructor.block == "" && len(beside) == 0 {
		return "", "kind: " + constructor.Kind, ""
	}
	if constructor.block == "" {
		return "", "kind: " + constructor.Kind, ", " + flow(beside)
	}
	head := []Option{{"family", constructor.family},
		{"species", constructor.Kind}}
	text := constructor.block + ": {" + flow(append(head, inside...)) + "}"
	if len(beside) > 0 {
		text += ", " + flow(beside)
	}
	return "  recipes:\n    " + constructor.Kind + ": {" + text + "}\n",
		"recipe: " + constructor.Kind, ""
}

// Place is the set Stanza writes, read by the set reader: the same checks
// a set file is given. The text comes back whether or not it was
// accepted, and so does the reader's own refusal.
func (constructor Constructor) Place(seed string, options []Option) (string,
	Set, error) {
	text, err := constructor.Stanza(seed, options)
	if err != nil {
		return "", Set{}, err
	}
	made, err := Read(constructor.Kind+".yaml", []byte(text))
	return text, made, err
}
