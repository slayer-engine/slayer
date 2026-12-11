# interfaces/movie

rg search terms: mp4, h264, aac, AVFoundation, QuickTime, film writer, NewSettings, Request, Pad, levels.csv, BT.709, ErrNeedsMacOS, sound track, movie writer

**What it is.** Writes frames and an optional soundtrack into an mp4 that QuickTime Player plays: H.264 High profile video and stereo AAC. It runs no other program; on macOS it calls AVFoundation through cgo (`bridge.m`). Elsewhere every call that would touch a file returns `ErrNeedsMacOS`, and the checks still run. The rules it enforces (height a multiple of 16, even width, BT.709 tags, level from `levels.csv`, index at the front, write to a hidden file then rename) are listed in `doc.go`.

**Where it sits.** Imported by 43 files (measured with rg), including `door`, `beatsanalysis`, `improv/cmd/searching`, `door/audition` and several `improv/` packages. It imports no other slayer package. Not to be confused with `interfaces/gif` (looping GIF) or `interfaces/file` (PNG).

**Start reading at.** `doc.go` for the rules; `settings.go` for `NewSettings` and the checks; `writer.go` for the writer; `bridge.m` for the AVFoundation side.

**Notes.** Needs cgo on darwin; `stub.go` builds elsewhere. `picks.yaml` holds the numbers the package chose, read by `picks.go`.
