package dispatch

import (
	"strings"
	"testing"
)

// smallWords is a complete, valid word-list file, small enough to break
// one part at a time.
const smallWords = `
kinds:
  - name: film
    words: [film, pixel]
  - name: camera
    words: [camera]
  - name: object-move
    words: [move]
  - name: compose
    words: [add, "put in"]
directions:
  - name: east
    words: [east]
  - name: up
    words: [up, higher]
quantities: [one, two]
back: [again]
articles: [the]
scene-skip: [sky]
weights: {film: 1, camera: 1, object-move: 3, compose: 6, unknown: 6,
          quantity: 1, direction: 1, object: 2, back: 2}
`

func TestTheShippedWordsAreRead(t *testing.T) {
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	if len(words.Kinds) != len(Kinds()) {
		t.Errorf("the shipped file lists %d kinds, not %d",
			len(words.Kinds), len(Kinds()))
	}
}

func TestTheShippedWeightsAreTheOnesTheBandsAreSetFor(t *testing.T) {
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"film": 1, "camera": 1, "object-move": 3,
		"compose": 6, "unknown": 6, "quantity": 1, "direction": 1,
		"object": 2, "back": 2}
	for key, weight := range want {
		if words.Weights[key] != weight {
			t.Errorf("weight %s is %d, not %d", key, words.Weights[key],
				weight)
		}
	}
}

func TestSmallWordsAreAccepted(t *testing.T) {
	if _, err := ReadWords("small", []byte(smallWords)); err != nil {
		t.Fatalf("the file the refusals start from is refused: %v", err)
	}
}

// anti-test of TestSmallWordsAreAccepted
func TestMalformedWordFilesAreRefused(t *testing.T) {
	refused := map[string]string{
		"a key nobody knows": smallWords + "colours: [red]\n",
		"not yaml":           "kinds: [unclosed\n",
		"no kinds":           strings.Replace(smallWords, "kinds:", "k:", 1),
		"a kind left out": strings.Replace(smallWords, "  - name: "+
			"compose\n    words: [add, \"put in\"]\n", "", 1),
		"a kind of no kind": strings.Replace(smallWords, "name: film",
			"name: sketch", 1),
		"an empty list": strings.Replace(smallWords, "[camera]", "[]", 1),
		"a capital":     strings.Replace(smallWords, "[camera]", "[Camera]", 1),
		"a double space": strings.Replace(smallWords, "put in",
			"put  in", 1),
		"a word twice": strings.Replace(smallWords, "[film, pixel]",
			"[film, film]", 1),
		"a word in two kinds": strings.Replace(smallWords, "[camera]",
			"[camera, film]", 1),
		"a word in two directions": strings.Replace(smallWords,
			"[east]", "[east, up]", 1),
		"no quantities": strings.Replace(smallWords, "[one, two]", "[]",
			1),
		"a weight left out": strings.Replace(smallWords, "back: 2",
			"", 1),
		"a weight that is not one": strings.Replace(smallWords,
			"back: 2", "back: 2, shine: 1", 1),
		"a weight below nothing": strings.Replace(smallWords, "back: 2",
			"back: -2", 1),
		"a weight that is not a number": strings.Replace(smallWords,
			"back: 2", "back: lots", 1),
		"no back words": strings.Replace(smallWords, "[again]", "[]", 1),
		"punctuation":   strings.Replace(smallWords, "[again]", "[\"a-b\"]", 1),
	}
	for name, text := range refused {
		t.Run(name, func(t *testing.T) {
			words, err := ReadWords("refused.yaml", []byte(text))
			if err == nil {
				t.Fatalf("accepted %q", name)
			}
			if !strings.Contains(err.Error(), "refused.yaml") &&
				!strings.Contains(err.Error(), "yaml") {
				t.Errorf("the refusal does not name the file: %v", err)
			}
			if len(words.Kinds) != 0 {
				t.Errorf("a refusal came with word lists")
			}
		})
	}
}
