package job

import (
	"fmt"
	"strconv"

	"github.com/slayer-engine/slayer/set"
)

const handStackLimit = 8
const paintingRevision = 1

// paintingForm checks the painting fields of a job on their own: hand
// names are unique, the stack names known hands and fits the eight-hand
// limit, and lens regions are well formed and do not overlap. It returns
// the key path and the reason for the first fault, or nil and "".
func paintingForm(wire document) ([]string, string) {
	f := wire.Film
	if f == nil {
		return nil, ""
	}
	names := make(map[string]bool, len(f.Hands))
	for i, h := range f.Hands {
		if names[h.Name] {
			return []string{"film", "hands", strconv.Itoa(i), "name"}, fmt.Sprintf("duplicate hand name %q", h.Name)
		}
		names[h.Name] = true
	}
	initial := len(f.Hands)
	if f.Stack != nil {
		initial = len(*f.Stack)
		for i, name := range *f.Stack {
			if !names[name] {
				return []string{"film", "stack", strconv.Itoa(i)}, fmt.Sprintf("unknown stack hand %q", name)
			}
		}
	}
	if initial > handStackLimit {
		return []string{"film", "stack"}, "initial stack exceeds eight hands"
	}
	if !f.painted() {
		return nil, ""
	}
	if where, why := paintRenderer(wire); why != "" {
		return where, why
	}
	if where, why := gpuFilmPainting(wire); why != "" {
		return where, why
	}
	if why := grainRefusal(f.Screen); why != "" {
		return []string{"film", "screen", "grain", "crystal"}, why
	}
	for i, r := range f.Lens {
		path := []string{"film", "lens", strconv.Itoa(i)}
		switch {
		case r.Min[0] >= r.Max[0] || r.Min[1] >= r.Max[1]:
			return path, "lens region minimum must precede its maximum on both axes"
		case r.Hand != "" && !names[r.Hand]:
			return append(path, "hand"), fmt.Sprintf("unknown lens hand %q", r.Hand)
		case r.Hand == "" && r.Stack != "":
			return append(path, "stack"), "lens stacking needs a hand"
		case r.Hand != "" && r.Stack != "replace" && initial >= handStackLimit:
			return append(path, "hand"), "pushing this hand exceeds the eight-hand stack"
		}
		if why := grainRefusal(r.Screen); why != "" {
			return append(path, "screen", "grain", "crystal"), why
		}
		for _, old := range f.Lens[:i] {
			if old.Min[0] < r.Max[0] && r.Min[0] < old.Max[0] && old.Min[1] < r.Max[1] && r.Min[1] < old.Max[1] {
				return path, "lens regions overlap"
			}
		}
	}
	return nil, ""
}

// grainRefusal gives the reason a screen's grain is refused, which is a
// crystal diameter that is not positive, or "" when it is acceptable or
// there is no grain.
func grainRefusal(s *Screen) string {
	if s != nil && s.Grain != nil && !(s.Grain.Micrometres() > 0) {
		return "grain crystal diameter must be positive"
	}
	return ""
}

// gpuNative is the one GPU renderer a painting may be drawn with.
const gpuNative = "gpu-native"

// gpuFilmPainting refuses, on gpu-native, a film's painting the GPU cannot
// draw yet: the voxel extant, a screen, or a lens region. The session
// refuses the same by name; refusing here says so before a job runs.
func gpuFilmPainting(wire document) ([]string, string) {
	f := wire.Film
	if wire.Renderer != gpuNative || f == nil {
		return nil, ""
	}
	switch {
	case f.Extant == "voxel":
		return []string{"film", "extant"}, "the voxel extant requires the cpu renderer"
	case f.Screen != nil:
		return []string{"film", "screen"}, "a painted screen requires the cpu renderer"
	case len(f.Lens) != 0:
		return []string{"film", "lens"}, "a lens region requires the cpu renderer"
	}
	return nil, ""
}

// paintRenderer refuses the job settings a painting cannot be drawn
// with: a renderer other than the CPU or gpu-native, already rendered
// frames, wire mode, an aperture, and the lighting shortcuts on the CPU.
// It returns the key path and the reason, or nil and "" when none applies.
func paintRenderer(wire document) ([]string, string) {
	switch {
	case wire.Renderer != "" && wire.Renderer != "cpu" && wire.Renderer != gpuNative:
		return []string{"renderer"}, "painting requires the cpu renderer or gpu-native"
	case wire.Scene.Frames != "":
		return []string{"scene", "frames"}, "painting cannot trace already rendered frames"
	case wire.Film != nil && wire.Film.Mode == modeWire:
		return []string{"film", "mode"}, "painting cannot draw wire mode"
	case wire.Film != nil && wire.Film.Aperture != 0:
		return []string{"film", "aperture"}, "painting requires a pinhole camera"
	}
	for _, name := range lightShortcuts {
		if wire.Renderer != gpuNative && wire.shortcut(name) {
			return []string{"film"}, "painting cannot use lighting shortcut " + name
		}
	}
	return nil, ""
}

// setPainting checks a job against the painting its set carries. A set
// with painting needs a renderer that can paint, and every hand its lamps
// and portals name must be one the job defines. It returns the key path
// and the reason for the first fault, or nil and "".
func setPainting(wire document, source set.Set) ([]string, string) {
	if !source.HasPainting() {
		return nil, ""
	}
	if where, why := paintRenderer(wire); why != "" {
		return where, why
	}
	if wire.Renderer == gpuNative {
		return []string{"renderer"}, "a set's painting, its portals and " +
			"the lamps that carry hands, requires the cpu renderer"
	}
	names := map[string]bool{}
	if wire.Film != nil {
		for _, h := range wire.Film.Hands {
			names[h.Name] = true
		}
	}
	known := func(name *string) bool { return name == nil || names[*name] }
	for _, lamp := range source.PaintLamps() {
		if !known(lamp.Carries.Hand) {
			return []string{"scene", "set"}, fmt.Sprintf("lamp %q names unknown hand %q", lamp.Name, *lamp.Carries.Hand)
		}
	}
	for _, portal := range source.Portals() {
		for _, side := range []set.Crossing{portal.Front, portal.Back} {
			if !known(side.Hand) {
				return []string{"scene", "set"}, fmt.Sprintf("portal %q names unknown hand %q", portal.Thing, *side.Hand)
			}
		}
	}
	return nil, ""
}
