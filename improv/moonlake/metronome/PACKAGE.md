# improv/moonlake/metronome

rg search terms: visual metronome, check the score by eye, beat squares,
raw rgb24 frames, ffmpeg rawvideo, bar and beat, measured or counted
through a break, cue flash, game run metronome

**What it is.** A command. A visual metronome for checking the score
against the song by eye. It writes raw rgb24 frames to stdout for ffmpeg:
one square per beat in the bar, flashing on each measured beat time (beat
one white, the rest green), the bar and beat large, a dot for measured or
counted through a break, and a band for each cue.

**Where it sits.** Imports `improv/moonlake/show`, which reads the score
and the cue sheet. Nothing imports it. Not to be confused with
`improv/visualizer`, which draws a tune's notes as scrolling lanes
and is "as the moonlake metronome does" in its own words.

**Start reading at.** `cli.go` for the `draw` verb and flags; `main.go`;
`meter_test.go` for the meter rules.

**Notes.** If the white square lands on the beat you feel, the bar's phase
is right (its doc comment).
