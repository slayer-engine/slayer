# improv/moonlake/mirrorlake

rg search terms: mirrorlake, matte painter's lake, mirror about the
horizon, grazing reflectance, ripple toward camera, far shore, top bottom
shore elevation degrees, pfm in out

**What it is.** A command. It reads a raw (PFM), and below the far shore
lays the picture mirrored about the horizon, at water's grazing
reflectance, with a ripple that grows toward the camera. It writes a raw
for `develop`. `mirrorlake in.pfm out.pfm top bottom shore`, the last three
being degrees of elevation.

**Where it sits.** Imports no slayer package, and nothing imports it. It
is the cheap water: `seawater` and `seamatte` put oceantex's water there
instead. `mistlake` takes the same three elevation arguments.

**Start reading at.** `main.go`, the whole program.

**Notes.** Not called by `render.sh` (measured with `rg`). The moonlake
README calls it "the first, plain mirrored lake, kept for comparison":
superseded by `seawater` and `seamatte`.
