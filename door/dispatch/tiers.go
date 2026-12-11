package dispatch

import (
	"errors"
	"fmt"
	"slices"

	"github.com/slayer-engine/scrith/slayerconfig"
)

// The model each default tier names, as a crush provider and model id.
// The middle tier names none.
const (
	smallProvider = "ollama"
	smallModel    = "qwen3:0.6b"
	largeProvider = "bonsai"
	largeModel    = "Ternary-Bonsai-27B-Abliterated-LowDeg-Q2_0.gguf"
)

// The score each default tier starts at. The small tier covers the
// scores of the camera and film cases of contrib/local-model, so a
// request that asks for no more than they do stays on it.
const (
	smallFrom  = 0  // defined: the first tier starts at nothing
	middleFrom = 12 // defined: one above the highest camera score seen
	largeFrom  = 24 // defined: twice the middle's start
)

// Tier is one model the dispatcher may choose: its name, the crush
// provider and model id behind it, the lowest score it covers, and the
// kinds of action it may take. A tier covers scores up to the next
// tier's From. A tier with no model is never asked: a request that
// wants it goes to the next tier up that has one.
type Tier struct {
	Name     string
	Provider string
	Model    string
	From     int
	Kinds    []Kind
}

// takes is whether the tier may take a kind of action.
func (tier Tier) takes(kind Kind) bool {
	return slices.Contains(tier.Kinds, kind)
}

// answers is whether the tier has a model to ask.
func (tier Tier) answers() bool {
	return tier.Model != ""
}

// DefaultTiers are the three tiers used when the settings name none:
// small takes camera and film, middle object moves, large adding and
// composing. Middle has no model, so its requests go to large.
func DefaultTiers() []Tier {
	return []Tier{
		{Name: "small", Provider: smallProvider, Model: smallModel,
			From: smallFrom, Kinds: []Kind{KindCamera, KindFilm}},
		{Name: "middle", From: middleFrom,
			Kinds: []Kind{KindObjectMove}},
		{Name: "large", Provider: largeProvider, Model: largeModel,
			From: largeFrom, Kinds: []Kind{KindCompose}},
	}
}

// TiersFrom is the tiers the settings declare, checked, or the default
// tiers when the settings declare none.
func TiersFrom(settings slayerconfig.Settings) ([]Tier, error) {
	if len(settings.DispatchTiers) == nothing {
		return DefaultTiers(), nil
	}
	var tiers []Tier
	var problems []error
	for _, declared := range settings.DispatchTiers {
		tier, err := tierOf(declared)
		problems = append(problems, err)
		tiers = append(tiers, tier)
	}
	problems = append(problems, CheckTiers(tiers))
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return tiers, nil
}

// tierOf is a declared tier as a Tier. A tier with no model line has no
// model. It refuses a model that is not a provider and an id, and a kind
// the dispatcher does not know.
func tierOf(declared slayerconfig.DispatchTier) (Tier, error) {
	tier := Tier{Name: declared.Name, From: declared.From}
	var problems []error
	switch {
	case len(declared.Model) == nothing:
	case len(declared.Model) == pair && declared.Model[nothing] != "" &&
		declared.Model[one] != "":
		tier.Provider, tier.Model = declared.Model[nothing],
			declared.Model[one]
	default:
		problems = append(problems, fmt.Errorf("tier %s: model is a "+
			"crush provider and a model id", declared.Name))
	}
	for _, name := range declared.Kinds {
		if !known(name) {
			problems = append(problems, fmt.Errorf("tier %s: %q is "+
				"not an action kind", declared.Name, name))
		}
		tier.Kinds = append(tier.Kinds, Kind(name))
	}
	return tier, errors.Join(problems...)
}

// CheckTiers refuses tiers that cannot be chosen between: none at all, a
// name empty or used twice, a first band that does not start at nothing,
// bands that do not rise, a tier that takes no kind, or a kind that no
// tier takes.
func CheckTiers(tiers []Tier) error {
	if len(tiers) == nothing {
		return errors.New("tiers: there are none")
	}
	problems := []error{}
	names := map[string]bool{}
	for place, tier := range tiers {
		if tier.Name == "" || names[tier.Name] {
			problems = append(problems, fmt.Errorf("tiers: the name %q "+
				"is empty or used twice", tier.Name))
		}
		names[tier.Name] = true
		problems = append(problems, checkBand(tiers, place))
		if len(tier.Kinds) == nothing {
			problems = append(problems, fmt.Errorf("tier %s: takes no "+
				"kind of action", tier.Name))
		}
	}
	problems = append(problems, checkCovered(tiers))
	if !slices.ContainsFunc(tiers, Tier.answers) {
		problems = append(problems, errors.New("tiers: no tier has a "+
			"model"))
	}
	return errors.Join(problems...)
}

// checkBand refuses a tier whose band does not start where the one
// below it ends: the first at nothing, each other above the one before.
func checkBand(tiers []Tier, place int) error {
	tier := tiers[place]
	if place == nothing && tier.From != nothing {
		return fmt.Errorf("tier %s: the first band starts at %d, not "+
			"at nothing", tier.Name, tier.From)
	}
	if place > nothing && tier.From <= tiers[place-one].From {
		return fmt.Errorf("tier %s: its band starts at %d, which is "+
			"not above %s's %d", tier.Name, tier.From,
			tiers[place-one].Name, tiers[place-one].From)
	}
	return nil
}

// checkCovered refuses tiers of which no one takes some kind.
func checkCovered(tiers []Tier) error {
	var problems []error
	for _, kind := range Kinds() {
		if !slices.ContainsFunc(tiers, func(tier Tier) bool {
			return tier.takes(kind)
		}) {
			problems = append(problems, fmt.Errorf("tiers: no tier "+
				"takes %s", kind))
		}
	}
	return errors.Join(problems...)
}

// Answer is the tier that answers for a wanted tier: the tier itself
// if it has a model, else the first above it that has. It is refused if
// the name is not a tier's, or no tier at or above has a model.
func Answer(tiers []Tier, wanted string) (Tier, error) {
	place := slices.IndexFunc(tiers, func(tier Tier) bool {
		return tier.Name == wanted
	})
	if place < nothing {
		return Tier{}, fmt.Errorf("dispatch: there is no tier named %q",
			wanted)
	}
	if found := slices.IndexFunc(tiers[place:], Tier.answers); found >=
		nothing {
		return tiers[place+found], nil
	}
	return Tier{}, fmt.Errorf("dispatch: no tier at or above %s has a "+
		"model", wanted)
}

// Choose is the tier wanted for a kind and a score. The score places the
// request in a band; the tier is the first at or above that band which
// may take the kind. Where none does, and for an unknown kind, it is the
// top tier. The tiers must have passed CheckTiers.
func Choose(tiers []Tier, kind Kind, score int) Tier {
	banded := nothing
	for place, tier := range tiers {
		if score >= tier.From {
			banded = place
		}
	}
	for _, tier := range tiers[banded:] {
		if tier.takes(kind) {
			return tier
		}
	}
	return tiers[len(tiers)-one]
}
