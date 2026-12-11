package dispatch

import (
	"slices"
	"strings"
	"unicode"
)

// Count is the features of a request made against a scene. previous is
// the request before it in the session, empty when there is none; a
// back-reference counts only when it is not.
func (words Words) Count(request string, scene Scene,
	previous string) Features {
	tokens := tokenize(request)
	return Features{
		Kind:       words.kindOf(tokens),
		Quantities: words.quantities(tokens),
		Directions: words.directions(tokens),
		Objects:    scene.referred(tokens, words.Articles),
		Back: previous != "" &&
			anyPhrase(tokens, words.Back),
	}
}

// has is whether the tokens hold the phrase, its words in a row.
func has(tokens []string, phrase string) bool {
	parts := tokenize(phrase)
	if len(parts) == nothing || len(parts) > len(tokens) {
		return false
	}
	for start := nothing; start+len(parts) <= len(tokens); start++ {
		if slices.Equal(tokens[start:start+len(parts)], parts) {
			return true
		}
	}
	return false
}

// anyPhrase is whether the tokens hold any of the phrases.
func anyPhrase(tokens, phrases []string) bool {
	return slices.ContainsFunc(phrases, func(phrase string) bool {
		return has(tokens, phrase)
	})
}

// hits is how many of a list's entries the tokens hold, each once.
func hits(tokens []string, list WordList) int {
	found := nothing
	for _, phrase := range list.Words {
		if has(tokens, phrase) {
			found++
		}
	}
	return found
}

// kindOf is the kind with the most entries found. A tie goes to the
// later kind, the more complex one. None found is KindUnknown.
func (words Words) kindOf(tokens []string) Kind {
	best, chosen := nothing, KindUnknown
	for _, kind := range Kinds() {
		count := hits(tokens, words.listFor(kind))
		if count > nothing && count >= best {
			best, chosen = count, kind
		}
	}
	return chosen
}

// listFor is the words that stand for a kind; empty if none are listed.
func (words Words) listFor(kind Kind) WordList {
	for _, list := range words.Kinds {
		if list.Name == string(kind) {
			return list
		}
	}
	return WordList{}
}

// quantities is the numbers in the tokens, written as digits or as the
// number words, each occurrence once.
func (words Words) quantities(tokens []string) int {
	counted := nothing
	for _, token := range tokens {
		if unicode.IsDigit(rune(token[nothing])) ||
			slices.Contains(words.Quantities, token) {
			counted++
		}
	}
	return counted
}

// directions is how many directions the tokens name, each once however
// many words name it.
func (words Words) directions(tokens []string) int {
	named := nothing
	for _, list := range words.Directions {
		if hits(tokens, list) > nothing {
			named++
		}
	}
	return named
}

// referred is how many objects of the scene the tokens refer to, each
// once, by identifier or by name.
func (scene Scene) referred(tokens, articles []string) int {
	counted := nothing
	for _, object := range scene.Objects {
		if object.mentioned(tokens, articles) {
			counted++
		}
	}
	return counted
}

// mentioned is whether the tokens hold the object's identifier or its
// name, the name without a leading article.
func (object Object) mentioned(tokens, articles []string) bool {
	if object.ID != "" && has(tokens, object.ID) {
		return true
	}
	name := tokenize(object.Name)
	for len(name) > nothing && slices.Contains(articles, name[nothing]) {
		name = name[one:]
	}
	return len(name) > nothing && has(tokens, strings.Join(name, " "))
}

// Mentions reports whether a request contains any whole phrase, using the
// same punctuation and case rules as the dispatcher's action vocabulary.
func Mentions(request string, phrases ...string) bool {
	return anyPhrase(tokenize(request), phrases)
}
