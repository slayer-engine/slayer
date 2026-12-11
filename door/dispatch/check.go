package dispatch

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// Source is the text of one file the check reads, and its name.
type Source struct {
	Name string
	Raw  []byte
}

// Check is a run of the dispatcher over cases, with nothing written and
// no model called.
type Check struct {
	// Words and Tiers are what the dispatcher is made of.
	Words Words
	Tiers []Tier
	// Scene is the scene file's text, for cases with no scene of their
	// own; empty means an empty scene.
	Scene Source
	// Cases are the cases files, each an array or lines of JSON.
	Cases []Source
	// Expect, when set, is the tier every case should be wanted on.
	Expect string
}

// Result is one case's decision, and the kinds its expected edit makes,
// if it carries one.
type Result struct {
	ID       string
	Decision Decision
	Expected []Kind
}

// agrees is whether the kind chosen is one the expected edit makes. A
// case with no expected edit agrees with any kind.
func (result Result) agrees() bool {
	return len(result.Expected) == nothing ||
		slices.Contains(result.Expected, result.Decision.Features.Kind)
}

// Run measures every case and writes, per case, the features, score and
// tier wanted, then a summary per tier. With Expect set, a case wanted on
// another tier is marked, and Run says how many were as an error.
func (check Check) Run(out io.Writer) error {
	results, err := check.measure()
	if err != nil {
		return err
	}
	for _, result := range results {
		fmt.Fprintln(out, check.line(result))
	}
	check.summarize(out, results)
	missed := check.missed(results)
	if missed > nothing {
		return fmt.Errorf("%d of %d cases did not land on %s", missed,
			len(results), check.Expect)
	}
	return nil
}

// measure is the dispatcher's decision for each case, in file order. The
// dispatcher has no log, so nothing is written.
func (check Check) measure() ([]Result, error) {
	if err := CheckTiers(check.Tiers); err != nil {
		return nil, err
	}
	run := Scene{}
	if check.Scene.Name != "" {
		var err error
		if run, err = check.Words.SceneFromYAML(check.Scene.Name,
			check.Scene.Raw); err != nil {
			return nil, err
		}
	}
	dispatcher := Dispatcher{Words: check.Words, Tiers: check.Tiers}
	var results []Result
	for _, source := range check.Cases {
		cases, err := ReadCases(source.Name, source.Raw)
		if err != nil {
			return nil, err
		}
		for _, one := range cases {
			result, err := check.decide(dispatcher, one, run)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
		}
	}
	return results, nil
}

// decide is the decision for one case against its scene.
func (check Check) decide(dispatcher Dispatcher, one Case,
	run Scene) (Result, error) {
	scene, err := check.Words.sceneOf(one, run)
	if err != nil {
		return Result{}, err
	}
	decision, err := dispatcher.Decide(one.words(), scene, one.Previous)
	return Result{ID: one.ID, Decision: decision,
		Expected: one.expectedKinds(scene)}, err
}

// line is one case's report line: the kind chosen, with the kinds the
// expected edit makes beside it when the case has one, the counts, the
// score, the tier wanted and, if another, the tier that answers.
func (check Check) line(result Result) string {
	features, decision := result.Decision.Features, result.Decision
	text := fmt.Sprintf("%-34s %-11s", result.ID, features.Kind)
	if len(result.Expected) > nothing {
		text += fmt.Sprintf(" expected=%-11s", joined(result.Expected))
	}
	text += fmt.Sprintf(" quantities=%d directions=%d objects=%d "+
		"back=%-5t score=%-3d tier=%s", features.Quantities,
		features.Directions, features.Objects, features.Back,
		decision.Score, decision.Wanted.Name)
	if decision.Tier.Name != decision.Wanted.Name {
		text += " answered=" + decision.Tier.Name
	}
	if !result.agrees() {
		text += "  KIND DIFFERS"
	}
	if check.Expect != "" && decision.Wanted.Name != check.Expect {
		text += "  MISSED, wanted " + check.Expect
	}
	return text
}

// joined is kinds as one word, a plus between them.
func joined(kinds []Kind) string {
	names := make([]string, nothing, len(kinds))
	for _, kind := range kinds {
		names = append(names, string(kind))
	}
	return strings.Join(names, "+")
}

// missed is how many cases were wanted on a tier other than the one
// expected.
func (check Check) missed(results []Result) int {
	missed := nothing
	for _, result := range results {
		if check.Expect != "" &&
			result.Decision.Wanted.Name != check.Expect {
			missed++
		}
	}
	return missed
}

// summarize writes, for each tier in order, its model, the cases wanted
// on it, and the lowest and highest score among them; then how many
// cases that carry an expected edit got a kind that edit makes.
func (check Check) summarize(out io.Writer, results []Result) {
	fmt.Fprintf(out, "\n%d cases\n", len(results))
	for _, tier := range check.Tiers {
		count, low, high := wantedOn(tier, results)
		fmt.Fprintf(out, "%-8s %s from %d: %d cases wanted%s\n",
			tier.Name, modelOf(tier), tier.From, count,
			spread(count, low, high))
	}
	carrying, agreed := nothing, nothing
	for _, result := range results {
		if len(result.Expected) > nothing {
			carrying++
			if result.agrees() {
				agreed++
			}
		}
	}
	fmt.Fprintf(out, "kind agrees with the expected edit: %d of %d "+
		"cases that carry one\n", agreed, carrying)
}

// wantedOn is how many results want the tier, and the lowest and highest
// score among them.
func wantedOn(tier Tier, results []Result) (count, low, high int) {
	for _, result := range results {
		score := result.Decision.Score
		if result.Decision.Wanted.Name != tier.Name {
			continue
		}
		if count == nothing || score < low {
			low = score
		}
		high = max(high, score)
		count++
	}
	return count, low, high
}

// modelOf is a tier's crush provider and model id, or that it has none.
func modelOf(tier Tier) string {
	if !tier.answers() {
		return "(no model)"
	}
	return tier.Provider + "/" + tier.Model
}

// spread says the lowest and highest score of a tier's cases, or nothing
// for a tier no case landed on.
func spread(count, low, high int) string {
	if count == nothing {
		return ""
	}
	return fmt.Sprintf(", scores %d to %d", low, high)
}
