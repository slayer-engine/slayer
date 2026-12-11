# improv/cascades/figure

rg search terms: radiance cascades figure, Osborne and Sannikov, figure 1,
brute force vs cascades, side by side png, flatland report, command figure,
arXiv 2408.14425

**What it is.** A command. It builds the scene of figure 1 of the radiance
cascades paper (Osborne and Sannikov 2024), solves it twice, by brute force
and by cascades, writes the three results side by side as one PNG, and
prints a report of how they differ.

**Where it sits.** Imports only `improv/cascades/flatland`, which holds the
grid, the ray marcher and both solvers. Nothing imports it. Not to be
confused with `flatland`: that is the library, this is the one program
that draws the paper's figure with it.

**Start reading at.** `scene.go` for the figure's scene; `main.go` for the
flags and the run; `report.go` for what is printed.

**Notes.** It is a test bed for the technique, not part of the renderer:
the only slayer package it imports is `flatland`.
