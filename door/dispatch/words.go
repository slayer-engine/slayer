package dispatch

import (
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/janearc/puzzlemouth/yamlfile"
)

// wordsName is the name the embedded file is read under, for refusals.
const wordsName = "dispatch/words.yaml"

// wordsFile is the word lists, as shipped.
//
//go:embed words.yaml
var wordsFile []byte

// wordPattern is one word of a request: letters with digits after them,
// or a number with an optional decimal part.
var wordPattern = regexp.MustCompile(`[a-z]+[0-9]*|[0-9]+(?:\.[0-9]+)?`)

// WordList is a name and the words or phrases that stand for it.
type WordList struct {
	Name  string   `yaml:"name"`
	Words []string `yaml:"words"`
}

// Words is every list the counts are taken from.
type Words struct {
	Kinds      []WordList `yaml:"kinds"`
	Directions []WordList `yaml:"directions"`
	Quantities []string   `yaml:"quantities"`
	Back       []string   `yaml:"back"`
	Articles   []string   `yaml:"articles"`
	Skip       []string   `yaml:"scene-skip"`
	// Weights is what each feature adds to a score, by name.
	Weights map[string]int `yaml:"weights"`
}

// DefaultWords is the word lists shipped in the package.
func DefaultWords() (Words, error) {
	return ReadWords(wordsName, wordsFile)
}

// ReadWords reads word lists from raw, the text of the file called name,
// and checks them. A file with a key it does not know, a list left out
// or empty, a word that is not lower case words, or a word listed twice
// is refused, and nothing is returned.
func ReadWords(name string, raw []byte) (Words, error) {
	var words Words
	if err := yamlfile.Read(name, raw, &words); err != nil {
		return Words{}, err
	}
	if err := words.check(name); err != nil {
		return Words{}, err
	}
	return words, nil
}

// tokenize is the words of text, lower case.
func tokenize(text string) []string {
	return wordPattern.FindAllString(strings.ToLower(text), everyMatch)
}

// check refuses lists that cannot be counted from.
func (words Words) check(name string) error {
	problems := []error{
		checkKinds(words.Kinds),
		checkLists("directions", words.Directions),
		checkWords("quantities", words.Quantities, true),
		checkWords("back", words.Back, true),
		checkWords("articles", words.Articles, false),
		checkWords("scene-skip", words.Skip, false),
		checkWeights(words.Weights),
	}
	if err := errors.Join(problems...); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// checkKinds refuses a kinds list that does not name each kind once, and
// the lists' own faults.
func checkKinds(lists []WordList) error {
	problems := []error{checkLists("kinds", lists)}
	seen := map[string]bool{}
	for _, list := range lists {
		if !known(list.Name) {
			problems = append(problems, fmt.Errorf("kinds: %q is not "+
				"a kind the dispatcher decides between", list.Name))
		}
		seen[list.Name] = true
	}
	for _, kind := range Kinds() {
		if !seen[string(kind)] {
			problems = append(problems, fmt.Errorf("kinds: %s is "+
				"not listed", kind))
		}
	}
	return errors.Join(problems...)
}

// checkLists refuses a section of named lists that has none, a name used
// twice or empty, an empty list, or a word that belongs to two lists.
func checkLists(section string, lists []WordList) error {
	if len(lists) == nothing {
		return fmt.Errorf("%s: there are none", section)
	}
	var problems []error
	names := map[string]bool{}
	owner := map[string]string{}
	for _, list := range lists {
		if list.Name == "" || names[list.Name] {
			problems = append(problems, fmt.Errorf("%s: the name %q "+
				"is empty or used twice", section, list.Name))
		}
		names[list.Name] = true
		label := section + " " + list.Name
		problems = append(problems, checkWords(label, list.Words, true))
		for _, word := range list.Words {
			if held, taken := owner[word]; taken && held != list.Name {
				problems = append(problems, fmt.Errorf("%s: %q is "+
					"also in %s", label, word, held))
			}
			owner[word] = list.Name
		}
	}
	return errors.Join(problems...)
}

// checkWords refuses a list that is empty when it may not be, or holds
// a word that is not lower case words with single spaces, or one twice.
func checkWords(label string, list []string, needed bool) error {
	if needed && len(list) == nothing {
		return fmt.Errorf("%s: there are none", label)
	}
	var problems []error
	seen := map[string]bool{}
	for _, word := range list {
		if word == "" || strings.Join(tokenize(word), " ") != word {
			problems = append(problems, fmt.Errorf("%s: %q is not "+
				"lower case words with single spaces", label, word))
		}
		if seen[word] {
			problems = append(problems, fmt.Errorf("%s: %q is listed "+
				"twice", label, word))
		}
		seen[word] = true
	}
	return errors.Join(problems...)
}
