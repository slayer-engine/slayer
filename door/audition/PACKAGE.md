# cheeptune/audition

rg search terms: audition, listen to tunes, keep or toss, votes.json,
tune library folder, piano roll film, cuts.json, local server, page
script, Load, Plate, Film

**What it is.** How a person listens to a folder of tunes and says which
to keep. For each tune it reads the score, the cue sheet checked against
it, and the piece rendered with the sheet's voicing. It draws a film of
the piano roll with the parts marked as they begin, writes it with
`interfaces/movie`, and serves a page on this machine for keep or toss
votes, saved in `votes.json`.

**Where it sits.** Used only by `door`, for the `tunes` verb. It leans
on `cheeptune` and `interfaces/movie`. Not to be confused with
`cheeptune`, which makes the sound.

**Start reading at.** `doc.go` for the design; `tune.go` for loading a
tune; `server.go` and `votes.go` for the page and votes.

**Notes.** None.
