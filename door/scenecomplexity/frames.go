package scenecomplexity

import (
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/slayer-engine/slayer/job"
)

// unknown is what a row says of a build word nothing embedded.
const unknown = "unknown"

// stamped is the build a row names: the stamp given, with each empty
// word read as unknown, and what Go embedded of itself and the source
// tree, which stays apart from the stamp.
func stamped(stamp Stamp) buildInfo {
	made := buildInfo{Version: knownOrUnknown(stamp.Version),
		BuiltAt:  knownOrUnknown(stamp.Built),
		Builder:  knownOrUnknown(stamp.Who),
		Sessions: knownOrUnknown(stamp.Sessions), GoVersion: unknown,
		VCSRevision: unknown, VCSModified: unknown}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return made
	}
	made.GoVersion = knownOrUnknown(info.GoVersion)
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			made.VCSRevision = knownOrUnknown(setting.Value)
		case "vcs.modified":
			made.VCSModified = knownOrUnknown(setting.Value)
		}
	}
	return made
}

// knownOrUnknown returns value, or unknown when value is empty.
func knownOrUnknown(value string) string {
	if value == "" {
		return unknown
	}
	return value
}

// sceneLabel names the scene a job selects: its named scene, smoke,
// set, frames path, or form.
func sceneLabel(wanted job.Job) string {
	scene := wanted.Scene()
	if name, ok := scene.Named(); ok {
		return "named:" + name
	}
	if number, ok := scene.Smoke(); ok {
		return fmt.Sprintf("smoke:%d", number)
	}
	if path, ok := scene.Set(); ok {
		return "set:" + path
	}
	if path, ok := scene.Frames(); ok {
		return "frames:" + path
	}
	return scene.Form()
}

// frameIndices returns the frame indexes to report. It returns every
// index when all is set, frame zero when spec is empty, and the indexes
// in spec otherwise: each a number, first or last, within the count and
// named once.
func frameIndices(spec string, all bool, count int) ([]int, error) {
	if count < 1 {
		return nil, fmt.Errorf("job has no frame times")
	}
	if all {
		indices := make([]int, count)
		for index := range count {
			indices[index] = index
		}
		return indices, nil
	}
	if spec == "" {
		return []int{0}, nil
	}
	seen := map[int]bool{}
	indices := []int{}
	for _, word := range strings.Split(spec, ",") {
		var index int
		switch word {
		case "first":
			index = 0
		case "last":
			index = count - 1
		default:
			var err error
			index, err = strconv.Atoi(word)
			if err != nil {
				return nil, fmt.Errorf("frame index %q is outside 0..%d",
					word, count-1)
			}
		}
		if index < 0 || index >= count {
			return nil, fmt.Errorf("frame index %q is outside 0..%d",
				word, count-1)
		}
		if seen[index] {
			return nil, fmt.Errorf("frame index %d is repeated", index)
		}
		seen[index] = true
		indices = append(indices, index)
	}
	return indices, nil
}
