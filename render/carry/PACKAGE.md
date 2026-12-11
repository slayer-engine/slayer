# render/carry

rg search terms: frame adapter, convert frame, ninjafilm frame, Ninja,
NinjaFrames, NinjaPixel, Slayer, SlayerPixel, two frame types, roll and lens

**What it is.** Converts between slayer's `scrith/render/frame` and ninjafilm's
frame type. The two have the same structure but separate type identities:
the tracer returns the first, ninjafilm's roll and lens accept the second.

**Where it sits.** Used by `render/colour`, `render/finish`, `session` and
`take`. Leans only on `scrith/render/frame` and `ninjafilm/frame`. Not to be
confused with `scrith/render/frame`, which defines the slayer frame.

**Start reading at.** `carry.go`.

**Notes.** Its own doc comment says the adapter can be removed when the
callers share one frame API.
