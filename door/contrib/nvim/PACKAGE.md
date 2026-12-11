# contrib/nvim

rg search terms: nvim, neovim, slayer.lua, slayer edit, job schema hover,
autoread, key that draws the job, Script

**What it is.** Holds `slayer.lua`, the nvim side of `slayer edit`: the
job schema for hover, autoread, and a key that draws the job. The Lua
file is the product. The Go package embeds it and `Script()` returns
its bytes, so the tool can write a copy where nvim can load it.

**Where it sits.** Used by `door` (the `edit` verb). It imports no other
slayer package.

**Start reading at.** `slayer.lua` for what nvim runs; `nvim.go` for
`Script`.

**Notes.** None.
