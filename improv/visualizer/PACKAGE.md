# improv/visualizer

rg search terms: visualizer, tune instruments in time, notes lanes,
playhead `BAR.BEAT.SIXTEENTH`, scrolling lanes, percussion lane, raw rgb24
frames, ffmpeg rawvideo, `NAME=SCORE#ROLE`, place a part by ear

**What it is.** A command. It draws a tune's instruments in time with its
music, for placing a part by ear and by eye. It writes raw rgb24 frames to
stdout for ffmpeg. At the top is the playhead's place as
`BAR.BEAT.SIXTEENTH`; under it is a lane for each instrument, its notes
scrolling past a fixed line, glowing while they sound.
`visualizer draw --fps 30 --width W --height H 'LEAD=lead.json#lead' ...`.

**Where it sits.** Imports `cheeptune` only. Nothing imports it. Not to be
confused with `improv/moonlake/metronome`, which flashes the beat of a
score against the song and reads moonlake's score and cues, not
cheeptune scores.

**Start reading at.** `cli.go` for the verb and lane arguments;
`lanes.go` and `paint.go` for the drawing.

**Notes.** The scores must agree on tempo and meter (its doc comment).
