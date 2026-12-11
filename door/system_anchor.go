package door

// system-anchor reports where a set's first binary stands at its
// authored still time, by the systemanchor package. It reads a set and
// prints; it writes nothing.

import (
	"errors"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/systemanchor"
)

// systemAnchorHelp is system-anchor's page.
const systemAnchorHelp = `# system-anchor

slayer system-anchor SET

Read SET and report its first binary's primary, companion and drop in world
coordinates, and any generated drop-orbiting bodies in map coordinates,
at its authored time. Positions use the set's world units; this does not
construct a new orbit or claim dynamical stability.
`

// declareSystemAnchor adds the system-anchor verb to the tool.
func declareSystemAnchor(made verbDeclarations) {
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("system-anchor", verb.NoShort,
		"report a binary's still positions", systemAnchorHelp,
		"Example_systemAnchor", reads, systemAnchored)
}

// systemAnchored reports the positions in the one set given.
func systemAnchored(call pzm.Call) error {
	if len(call.Args()) != 1 {
		return errors.New("system-anchor: say one SET")
	}
	return systemanchor.Locate(call.Args()[0], call.Out())
}
