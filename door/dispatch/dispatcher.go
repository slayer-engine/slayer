package dispatch

// Dispatcher chooses tiers and, when it has a log, records what it
// chose and what became of it.
type Dispatcher struct {
	// Words are the lists the features are counted from.
	Words Words
	// Tiers are the tiers to choose between, already checked.
	Tiers []Tier
	// Log, when set, is where each decision and outcome is written.
	Log *Log
}

// Decision is the tier chosen for a request, and why.
type Decision struct {
	Request  string
	Features Features
	Score    int
	// Wanted is the tier the score and kind call for.
	Wanted Tier
	// Tier is the tier that answers: Wanted, or the next above it that
	// has a model.
	Tier Tier
}

// Decide counts the request against the scene, scores it and chooses
// the tier. previous is the request before it in the session, if any.
// With a log, the decision is written first; a log that cannot be
// written refuses the decision, as does a wanted tier with no model at
// or above it.
func (dispatcher Dispatcher) Decide(request string, scene Scene,
	previous string) (Decision, error) {
	features := dispatcher.Words.Count(request, scene, previous)
	score := dispatcher.Words.Score(features)
	wanted := Choose(dispatcher.Tiers, features.Kind, score)
	decision := Decision{Request: request, Features: features,
		Score: score, Wanted: wanted}
	answered, err := Answer(dispatcher.Tiers, wanted.Name)
	if err != nil {
		return decision, err
	}
	decision.Tier = answered
	return decision, dispatcher.write(decision, eventDecision, "", "")
}

// Report records the outcome of using a decision's tier and gives the
// tier to try next: none for a success and none from the top tier.
func (dispatcher Dispatcher) Report(decision Decision,
	outcome Outcome) (Tier, bool, error) {
	next, found, err := Next(dispatcher.Tiers, decision.Tier.Name, outcome)
	if err != nil {
		return Tier{}, false, err
	}
	return next, found, dispatcher.write(decision, eventOutcome,
		next.Name, string(outcome))
}

// write appends a line for the decision, if there is a log.
func (dispatcher Dispatcher) write(decision Decision, event,
	escalation, outcome string) error {
	if dispatcher.Log == nil {
		return nil
	}
	return dispatcher.Log.Append(Entry{Event: event,
		Request: decision.Request, Features: decision.Features,
		Score: decision.Score, Wanted: decision.Wanted.Name,
		Tier: decision.Tier.Name, Escalation: escalation,
		Outcome: outcome})
}
