# render/progress

rg search terms: render progress, Band, Sink, Meter, share done, time left,
rows finished, Plain, Human, Due, throttle, still progress, progress line

**What it is.** What a renderer reports while a frame is in flight, and a
meter that turns the reports into something to show. A `Band` names rows
that are finished; a `Sink` receives bands; a `Meter` answers with share
done, time spent and time left; `Plain` and `Human` write a line, and `Due`
says whether to write one now. A band carries no pixels.

**Where it sits.** Used by `door`, `gpu` and `session`. It imports no
slayer package.

**Start reading at.** `progress.go` for `Band` and `Sink` and the design
comment; `meter.go`; `lines.go`.
