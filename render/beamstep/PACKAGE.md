# render/beamstep

rg search terms: narrow light beam, volume integration, ray step, refine
sampling, Beams, Of, Refinement, MaximumSplits, RadialSamples, beam tails,
lamp beam, choices.yaml

**What it is.** Decides how finely a ray should be stepped through a volume
when it may cross a narrow beam of light. Given the scene's lamps it builds
`Beams`, and for a ray it answers with a `Refinement`: more sampling effort
near a beam. Bounds choose effort only; they never throw away a beam's tail.

**Where it sits.** Used by `gpu` and `trace`. Leans on `scrith/scene/thing` (lamps),
`maths`, `emit` and `scrith/maths/strategies/scrooge`. Not to be confused with
`render/shortcut`, which describes approximations with error budgets;
beamstep only adds samples.

**Start reading at.** `beamstep.go` for `Of`, `Beams` and `Refinement`;
`choices.yaml` for the picked numbers it reads.
