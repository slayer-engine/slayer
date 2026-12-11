# improv/moonlake/slate

rg search terms: slate, clapperboard, frame timing over the frame, frame
number, minutes and seconds into the song, bar and beat, fire lit since,
cue.env, hud, still matched to the film

**What it is.** A command. It writes a frame's timing over the frame, as
a clapperboard does, so a still can be matched to its place in the film. In
the top left it draws the frame number, minutes and seconds into the song,
the bar and beat from the cues, and the time since the fire was lit and
since its newest strike. `slate cue.env seconds fps frame.png`; the PNG is
drawn over in place.

**Where it sits.** Imports `hud` only. Nothing imports it. `cue.env` is
what `cueshow` writes, and `render.sh` calls it when `SLATE` is set.

**Start reading at.** `main.go`.

**Notes.** It reads `cueshow`'s output as text, not `show` directly.
