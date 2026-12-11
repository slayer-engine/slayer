# interfaces/terminal

rg search terms: terminal cells, sextants, Chop, Draw, Picture, Cells, Live, OpenLive, Stream, NewStream, ParseSize, Measure, Key, Decoder, ansi frames, raw mode, resize, LeaveOnSignal

**What it is.** The terminal as an output and an input. It converts an image to terminal cells (`Chop`: two colours and a sextant glyph per cell), writes cells to the screen (`Draw`), measures the display (`Measure`), and takes a terminal over for live use: raw mode, a key decoder, resize events and giving the terminal back on a signal. `Stream` yields frames from a `Source` for `-cells` output.

**Where it sits.** Imported by 34 files (measured with rg), among them `improv/cmd/orbital`, `demo`, `door`, `hud`, `render/live`, `render/smokejudge` and `interfaces/learn`. It leans on `render/colour`. Not to be confused with `render/cells`, which makes the cells a scene draws into, or `interfaces/learn`, which turns cells back into an image.

**Start reading at.** `terminal.go` for the types and the size; `cells.go` for `Chop`; `live.go` and `keys.go` for the live mode; `stream.go` for streaming.

**Notes.** `mocks/` holds the generated mocks for `Source` and `io.Writer`. The live tests have darwin pty files (`*_darwin_test.go`).
