package door

// weather-landmarks selects two weather features of a set's flowing
// body before a paired-camera observation, by the weatherlandmarks
// package. It reads a weather checkpoint already kept in the cache,
// never runs the weather, and writes nothing.

import (
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/weatherlandmarks"
)

// weatherLandmarksHelp is weather-landmarks's page.
const weatherLandmarksHelp = `# weather-landmarks

slayer weather-landmarks SET

Reads SET's first generated flowing body, its cached GPU weather checkpoint,
and its disc and second cameras. Samples spin on a one-degree latitude and
longitude grid, chooses the strongest two points at least twenty degrees
apart and comfortably visible and sunlit from both cameras, then independently
projects their positions with pinhole geometry. Writes nothing. The selected
points are candidates, not proof of visible or coherent structures.
`

// declareWeatherLandmarks adds the weather-landmarks verb to the tool.
func declareWeatherLandmarks(made verbDeclarations) {
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("weather-landmarks", verb.NoShort,
		"select weather features for a camera comparison",
		weatherLandmarksHelp, "Example_weatherLandmarks", reads,
		weatherlandmarks.Scan)
}
