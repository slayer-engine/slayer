package dispatch

import (
	"fmt"
	"slices"
)

// Outcome is what the caller found when it used a tier's answer.
type Outcome string

// The outcomes a caller reports.
const (
	// OutcomeSuccess is an answer that was applied and accepted.
	OutcomeSuccess Outcome = "success"
	// OutcomeResolverRefused is an action the resolver refused.
	OutcomeResolverRefused Outcome = "resolver-refused"
	// OutcomeAssessRefused is a scene slayer's assess refused.
	OutcomeAssessRefused Outcome = "assess-refused"
	// OutcomeMismatch is an edit that did not match the request.
	OutcomeMismatch Outcome = "edit-mismatch"
)

// Outcomes is every outcome a caller may report.
func Outcomes() []Outcome {
	return []Outcome{OutcomeSuccess, OutcomeResolverRefused,
		OutcomeAssessRefused, OutcomeMismatch}
}

// ParseOutcome is the outcome a word names, or a refusal that lists the
// ones there are.
func ParseOutcome(word string) (Outcome, error) {
	for _, outcome := range Outcomes() {
		if string(outcome) == word {
			return outcome, nil
		}
	}
	return "", fmt.Errorf("dispatch: %q is not an outcome; the outcomes "+
		"are %v", word, Outcomes())
}

// Next is the tier to try after the named tier had an outcome. A success
// has none to try. A failure has the next tier up that has a model, and
// none from the top. It never goes down. A tier or an outcome not known
// is refused.
func Next(tiers []Tier, current string, outcome Outcome) (Tier, bool,
	error) {
	if _, err := ParseOutcome(string(outcome)); err != nil {
		return Tier{}, false, err
	}
	for place, tier := range tiers {
		if tier.Name != current {
			continue
		}
		if outcome == OutcomeSuccess {
			return Tier{}, false, nil
		}
		above := tiers[place+one:]
		if found := slices.IndexFunc(above, Tier.answers); found >=
			nothing {
			return above[found], true, nil
		}
		return Tier{}, false, nil
	}
	return Tier{}, false, fmt.Errorf("dispatch: there is no tier named %q",
		current)
}
