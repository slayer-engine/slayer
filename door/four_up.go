package door

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/interfaces/multicam"
	"github.com/slayer-engine/slayer/job"
)

const fourUpHelp = `# four-up

slayer four-up MAIN.mp4 TOP-RIGHT.mp4 BOTTOM-LEFT.mp4 BOTTOM-RIGHT.mp4 --out REVIEW.mp4

Assemble four synchronized movies in reading order. The first defines
the zero-based constant frame rate and frame count; every other camera
must match. The film
uses four native half-portrait cells. Smaller or differently shaped
pictures fit inside their cell with their display aspect ratio intact.
The main movie supplies the single stereo track. Verify the output
frame timestamps and copied audio packets before publishing the MP4.
Requires FFmpeg with VideoToolbox HEVC and ffprobe on the assembly Mac.
`

// declareFourUp registers the four-up subcommand for assembling synchronized camera movies.
func declareFourUp(made verbDeclarations, env Env) {
	facts := verb.NewFacts(verb.WritesTo("a new verified MP4"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("four-up", verb.NoShort, "assemble synchronized camera coverage", fourUpHelp, "Example_fourUp", facts, func(call pzm.Call) error {
		if len(call.Args()) != 4 || !strings.EqualFold(filepath.Ext(call.Value("out")), ".mp4") {
			return fmt.Errorf("needs four camera movies and --out REVIEW.mp4")
		}
		resolve := func(path string) string {
			if filepath.IsAbs(path) {
				return path
			}
			return filepath.Join(env.directory, path)
		}
		var films [4]string
		for i, p := range call.Args() {
			films[i] = resolve(p)
		}
		for _, preset := range job.Presets() {
			if preset.Name() != "half-portrait" {
				continue
			}
			w, h := preset.Size()
			if call.DryRun() {
				_, err := fmt.Fprintf(call.Out(), "would assemble four %dx%d cells into %s\n", w, h, call.Value("out"))
				return err
			}
			return multicam.FourUp(env.ctx, films, resolve(call.Value("out")), w, h)
		}
		return fmt.Errorf("missing half-portrait film preset")
	}, pzm.Value("out", verb.NoShort, "new synchronized four-camera MP4"))
}
