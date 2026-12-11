# improv/moonlake/pfmstat

rg search terms: pfmstat, pfm statistics, largest value, mean, tenth of
rows, where a raw's light is, dark raw

**What it is.** A command. `pfmstat in.pfm` prints a PFM's largest value,
its mean, and the mean of each tenth of its rows from the top, so a dark
raw says where its light is.

**Where it sits.** One file, `main.go`; it imports no slayer package and
nothing imports it. The moonlake README lists it as a debugging aid.

**Start reading at.** `main.go`.

**Notes.** It reads the PFM header and pixels inline in `main`; `mist`
and `matte` each have their own `Read` too, so the format is read in at
least three places (measured with `go doc` and by reading `main.go`).
