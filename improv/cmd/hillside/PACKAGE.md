# improv/cmd/hillside

rg search terms: hillside, made things, spruce, fern, boulder, campfire, spotlight, maser, -prove, -raw, -variety, -apart, seeded places, command line draw

**What it is.** A command that draws a hillside of made things: as many spruces, ferns, stones, logs, cans, campfires, spotlights and masers as are asked for by flag, each from the manufactory, each from its own seed, stood on a ground at seeded places. `-raw` keeps the picture's light; `-prove` draws nothing and re-makes sampled pixels of a raw to prove them bit for bit.

**Where it sits.** A main package of 70 lines; nothing imports it. It imports only `session`, which does the work. Not to be confused with `session`, which is the engine, or `door/cmd/slayer`, which draws through `door`.

**Start reading at.** `main.go` for the flags and the call into `session`; the doc comment there is the flag reference.

**Notes.** The doc comment lists many flags (`-spruce`, `-fern`, `-gpu`, `-cpuprofile`) but the file is 70 lines and holds none of that logic, so the code behind the flags is in `session`. I did not check whether each documented flag is still read.
