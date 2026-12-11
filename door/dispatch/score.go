package dispatch

import (
	"errors"
	"fmt"
	"slices"
)

// The weights that are not a kind's: what each count adds to a score.
// Each kind's weight is keyed by the kind's name.
const (
	weightUnknown   = "unknown"
	weightQuantity  = "quantity"
	weightDirection = "direction"
	weightObject    = "object"
	weightBack      = "back"
)

// weightKeys is every key the weights hold: the kinds, then the rest.
func weightKeys() []string {
	keys := []string{weightUnknown, weightQuantity, weightDirection,
		weightObject, weightBack}
	for _, kind := range Kinds() {
		keys = append(keys, string(kind))
	}
	return keys
}

// Score is the features as one whole number: the kind's weight, then
// each count times its weight, and the back-reference's weight if there
// is one. The weights are in words.yaml.
func (words Words) Score(features Features) int {
	score := words.Weights[string(features.Kind)] +
		features.Quantities*words.Weights[weightQuantity] +
		features.Directions*words.Weights[weightDirection] +
		features.Objects*words.Weights[weightObject]
	if features.Back {
		score += words.Weights[weightBack]
	}
	return score
}

// checkWeights refuses weights that lack a key, hold one that is not
// one, or give a weight below nothing.
func checkWeights(weights map[string]int) error {
	var problems []error
	keys := weightKeys()
	for _, key := range keys {
		if _, found := weights[key]; !found {
			problems = append(problems, fmt.Errorf("weights: %s is "+
				"not given", key))
		}
	}
	for key, weight := range weights {
		if !slices.Contains(keys, key) {
			problems = append(problems, fmt.Errorf("weights: %q is "+
				"not a weight", key))
		}
		if weight < nothing {
			problems = append(problems, fmt.Errorf("weights: %s is "+
				"%d, below nothing", key, weight))
		}
	}
	return errors.Join(problems...)
}
