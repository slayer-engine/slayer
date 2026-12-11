package set

import (
	"strings"
	"testing"
)

// TestConstructorOfAnimalSpecies finds the family that makes a species,
// and gives the animal options.
func TestConstructorOfAnimalSpecies(t *testing.T) {
	orca := ConstructorOf("orca")
	if orca.family != "whale" || orca.block != "animal" {
		t.Fatalf("orca is %q %q", orca.block, orca.family)
	}
	names := []string{}
	for _, parameter := range orca.Parameters() {
		names = append(names, parameter.Name)
	}
	if strings.Join(names, " ") !=
		"seed pose count representation study phase seconds" {
		t.Errorf("orca takes %v", names)
	}
}

// TestConstructorOfPlainKind: a kind no book names takes no options but a
// seed, and is placed by its name.
func TestConstructorOfPlainKind(t *testing.T) {
	log := ConstructorOf("log")
	if log.block != "" || len(log.Params) != 0 {
		t.Fatalf("log is %+v", log)
	}
	if _, _, err := log.Place("", nil); err != nil {
		t.Errorf("a plain kind was refused: %v", err)
	}
}

// TestPlaceIsRead: what Place writes is a set the reader accepts, for a
// recipe with options inside the block and beside it.
func TestPlaceIsRead(t *testing.T) {
	text, made, err := ConstructorOf("orca").Place("3",
		[]Option{{"pose", "swim"}})
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if _, found := made.Recipe("orca"); !found {
		t.Error("the read set has no recipe orca")
	}
	if !strings.Contains(text, "pose: swim}") || !strings.Contains(text,
		"seed: 3,") {
		t.Errorf("the stanza is %s", text)
	}
}

// TestPlaceRefusesWithTheReadersWords: an unknown option, an out of range
// count and a seed out of range are refused. The reader checks a set's
// schema before it reads any key, so the count's refusal is the schema's,
// which names the largest count it allows.
func TestPlaceRefusesWithTheReadersWords(t *testing.T) {
	orca := ConstructorOf("orca")
	for name, test := range map[string]struct {
		seed    string
		options []Option
		want    string
	}{
		"unknown": {"", []Option{{"bogus", "1"}}, "bogus"},
		"count": {"", []Option{{"count", "5001"}},
			"maximum: got 5,001, want 5,000"},
		"seed": {"-1", nil, "seed"},
		"word": {"", []Option{{"pose", "cartwheel"}}, "pose"},
	} {
		if _, _, err := orca.Place(test.seed, test.options); err == nil ||
			!strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: got %v, want it to say %q", name, err, test.want)
		}
	}
}

// TestPlaceRefusesAnOptionThatCannotBeWritten: a name with a colon in it
// is refused before anything is written.
func TestPlaceRefusesAnOptionThatCannotBeWritten(t *testing.T) {
	_, _, err := ConstructorOf("orca").Place("", []Option{{"a: b", "1"}})
	if err == nil || !strings.Contains(err.Error(), "not a name") {
		t.Errorf("got %v", err)
	}
}

// TestScalarReadsBack: numbers and plain words stay as they are, and
// anything else, and the words YAML takes for other things, are quoted.
func TestScalarReadsBack(t *testing.T) {
	for given, want := range map[string]string{"3": "3", "swim": "swim",
		"@mention": `"@mention"`, "yes": `"yes"`, "a b": `"a b"`} {
		if got := scalar(given); got != want {
			t.Errorf("scalar(%q) = %s, want %s", given, got, want)
		}
	}
}
