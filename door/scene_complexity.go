package door

// scene-complexity reports the geometry the scene of each checked job
// constructs, by scenecomplexity's Write: one JSON row for each frame
// time asked, with no frame drawn. It writes nothing and opens no
// Metal device.

import (
	"errors"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/door/scenecomplexity"
)

// The flags of scene-complexity, as they were when the tool stood alone.
const (
	complexityFramesFlag = "frames"
	complexityAllFlag    = "all"
)

// sceneComplexityHelp is scene-complexity's page.
const sceneComplexityHelp = `# scene-complexity

scene-complexity JOB.yaml...

Opens each checked Slayer job, constructs its scene and writes one JSON
line for each frame time asked: frame 0 by default. --frames takes
comma-separated indexes, or first and last; --all takes every frame
time of each job. The two are not given together. The counts are the
scene's current geometry, not a working-set or GPU-memory estimate.

A job or frame that fails stays in the output as an error row, the rest
are still reported, and the exit is a failure. Heard listening and
continuous-field scenes, and smokes with bands, a gauge or a palette,
are refused by the session and appear as error rows. Nothing is drawn.
An all-frame report of a long film can be slow: each time builds its
scene.
`

// declareSceneComplexity adds the scene-complexity verb to the tool.
func declareSceneComplexity(made verbDeclarations, env Env) {
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("scene-complexity", verb.NoShort, "inspect actual "+
		"constructed scene geometry without drawing", sceneComplexityHelp,
		"Example_sceneComplexity", reads, func(call pzm.Call) error {
			return sceneComplexity(env, call)
		},
		pzm.Value(complexityFramesFlag, verb.NoShort,
			"comma-separated indexes or first/last; default 0"),
		pzm.Switch(complexityAllFlag, verb.NoShort,
			"inspect every frame time in each job"))
}

// sceneComplexity checks the call and writes the rows of its jobs.
func sceneComplexity(env Env, call pzm.Call) error {
	if len(call.Args()) == 0 {
		return errors.New("scene-complexity: needs one or more job files")
	}
	if call.On(complexityAllFlag) && call.Given(complexityFramesFlag) {
		return errors.New("scene-complexity: use either --all or " +
			"--frames")
	}
	return scenecomplexity.Write(env.ctx, scenecomplexity.Request{
		Paths: call.Args(), Frames: call.Value(complexityFramesFlag),
		All: call.On(complexityAllFlag), Stamp: scenecomplexity.Stamp{
			Version: env.build.build, Built: env.build.built,
			Who: env.build.who, Sessions: env.build.sessions},
		Settings: env.build.settings},
		call.Out())
}
