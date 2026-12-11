package dispatch

import "testing"

func TestAFailureGoesToTheNextTierUpThatHasAModel(t *testing.T) {
	tiers := DefaultTiers()
	steps := map[string]string{"small": "large", "middle": "large"}
	for _, outcome := range []Outcome{OutcomeResolverRefused,
		OutcomeAssessRefused, OutcomeMismatch} {
		for from, want := range steps {
			next, found, err := Next(tiers, from, outcome)
			if err != nil || !found || next.Name != want {
				t.Errorf("%s after %s: %q, %v, %v", from, outcome,
					next.Name, found, err)
			}
		}
	}
}

// anti-test of TestAFailureGoesToTheNextTierUpThatHasAModel
func TestTheTopTierHasNoNextTier(t *testing.T) {
	for _, outcome := range Outcomes() {
		next, found, err := Next(DefaultTiers(), "large", outcome)
		if err != nil || found || next.Name != "" {
			t.Errorf("after %s the top tier gave %q, %v, %v", outcome,
				next.Name, found, err)
		}
	}
}

// anti-test of TestAFailureGoesToTheNextTierUpThatHasAModel
func TestASuccessEscalatesNowhere(t *testing.T) {
	for _, from := range []string{"small", "middle", "large"} {
		next, found, err := Next(DefaultTiers(), from, OutcomeSuccess)
		if err != nil || found || next.Name != "" {
			t.Errorf("a success on %s gave %q, %v, %v", from, next.Name,
				found, err)
		}
	}
}

func TestAFailureStepsThroughEveryTierThatHasAModel(t *testing.T) {
	tiers := DefaultTiers()
	tiers[1].Provider, tiers[1].Model = "ollama", "middle-model"
	next, found, err := Next(tiers, "small", OutcomeMismatch)
	if err != nil || !found || next.Name != "middle" {
		t.Errorf("small went to %q, %v, %v", next.Name, found, err)
	}
}

func TestNeverDown(t *testing.T) {
	tiers := DefaultTiers()
	for place, tier := range tiers {
		for _, outcome := range Outcomes() {
			next, found, _ := Next(tiers, tier.Name, outcome)
			if found && next.From <= tiers[place].From {
				t.Errorf("%s after %s went to %s, which is not above",
					tier.Name, outcome, next.Name)
			}
		}
	}
}

func TestAnUnknownTierOrOutcomeIsRefused(t *testing.T) {
	if _, _, err := Next(DefaultTiers(), "huge",
		OutcomeMismatch); err == nil {
		t.Error("a tier that is not there was accepted")
	}
	if _, _, err := Next(DefaultTiers(), "small",
		Outcome("exploded")); err == nil {
		t.Error("an outcome that is not one was accepted")
	}
	if _, err := ParseOutcome("success"); err != nil {
		t.Errorf("success was refused: %v", err)
	}
	if _, err := ParseOutcome("worked"); err == nil {
		t.Error("worked was accepted as an outcome")
	}
}
