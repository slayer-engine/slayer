# beatsanalysis

rg search terms: beat grid, estimated beats, audio analysis, analyse, tempo estimate, drum stem, score never replaced, editorial approval, audioHash, beats.Settings

**What it is.** Reads an audio file and writes an editable beat grid, marked as an estimate. It never edits the audio and never replaces an existing score: `writeNew` refuses a file that already exists, so human corrections stay. `Analyse` takes a `Request` (the audio, an optional drum stem, the new score's path and checked `beats.Settings`) and says what it found to a writer. A stem of a different length than the original is refused rather than aligned by its start.

**Where it sits.** Imported only by `door`, whose `beats` verb (`slayer beats AUDIO --out SCORE.yaml`) checks the flags and calls `Analyse`. It leans on `beats` (the analysis and the grid) and `interfaces/movie` (the sound type). It is its own package, not part of `beats`, so that `beats` and the packages that use it (`cuesheet`) do not take on the movie reader. Not to be confused with `beats`, the library of the grid.

**Start reading at.** `beatsanalysis.go`: `Analyse`, then `analysisSound`, `audioHash` and `writeNew`.

**Notes.** The tool was `cmd/beats` with one verb, `analyse`; the verb takes that verb's arguments directly.
