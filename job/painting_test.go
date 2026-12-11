package job

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

const paintedFilm = `film:
  hands:
    - {name: under, kind: acrylic, pigments: {palette: wn-professional-acrylic}}
    - {name: wash, kind: watercolor, profile: {rim: 0.2}, rays: all}
  stack: [under]
  screen: {grain: {crystal: 0.8um, seed: 18446744073709551614}}
  lens: [{min: [0.5, 0], max: [1, 1], hand: wash, screen: {view: sextants}}]
`

func TestPaintingResolvesDetachedInitialAndLensState(t *testing.T) {
	for _, tc := range []struct {
		stack string
		names []string
	}{{"  stack: []\n", []string{}}, {"", []string{"under", "wash"}}, {"  stack: [wash, under]\n", []string{"wash", "under"}}} {
		text := strings.Replace(paintedFilm, "  stack: [under]\n", tc.stack, 1)
		j := read(t, still+text)
		j, err := j.With(Width(20))
		if err != nil {
			t.Fatal(err)
		}
		p, active := j.Film().Painting()
		if !active || !slices.Equal(p.Stack, tc.names) || p.Extant != "ray3d" || p.Hands[0].Rays != "primary" || p.Hands[1].Rays != "all" || p.Lens[0].Stack != "push" || p.Screen.Grain.Micrometres() != 0.8 || p.Screen.Grain.Seed != 18446744073709551614 {
			t.Fatalf("bad initial state %+v", p)
		}
		p.Hands[0].Pigments.Palette = "other"
		p.Hands[1].Profile["rim"] = 1
		p.Screen.Grain.Seed = 2
		p.Lens[0].Screen.View = "other"
		if len(p.Stack) > 0 {
			p.Stack[0] = "other"
		}
		q, _ := j.Film().Painting()
		if q.Hands[0].Pigments.Palette != "wn-professional-acrylic" || q.Hands[1].Profile["rim"] != 0.2 || q.Screen.Grain.Seed == 2 || q.Lens[0].Screen.View != "sextants" || !slices.Equal(q.Stack, tc.names) {
			t.Fatal("job exposes mutable film data")
		}
	}
	if _, ok := read(t, still+"film: {extant: ray3d}\n").Film().Painting(); ok {
		t.Fatal("default ray3d enables painting")
	}
}

func TestPaintingKeysCoverEveryLayer(t *testing.T) {
	base := still + paintedFilm
	if !bytes.Contains(read(t, base).Canonical(), []byte(`"painting-revision":`)) {
		t.Fatal("missing painting revision")
	}
	for _, tc := range [][2]string{
		{"kind: acrylic", "kind: oil"},
		{"under", "base"},
		{"rays: all", "rays: primary"},
		{"rim: 0.2", "rim: 0.3"},
		{"wn-professional-acrylic", "wn-galeria-acrylic"},
		{"[under]", "[]"},
		{"[under]", "[wash, under]"},
		{"[under]", "[under, wash]"},
		{"0.8um", "1.6um"},
		{"18446744073709551614", "18446744073709551615"},
		{"min: [0.5, 0]", "min: [0, 0]"},
		{"hand: wash", "hand: under"},
		{"hand: wash", "hand: wash, stack: replace"},
		{"hand: wash", "hand: wash, extant: voxel"},
		{", screen: {view: sextants}", ""},
		{"film:\n", "film:\n  extant: voxel\n"},
	} {
		other := strings.ReplaceAll(base, tc[0], tc[1])
		if got := movedFrom(keysOf(t, base), keysOf(t, other)); got != (moved{true, true, true}) {
			t.Errorf("%s -> %s: key changes %+v", tc[0], tc[1], got)
		}
	}
	for _, tc := range [][2]string{
		{"  stack: [under]\n", "  stack: [under, wash]\n"},
		{"hand: wash", "hand: wash, stack: push"},
		{"0.8um", "0.80um"},
		{"kind: acrylic", "kind: acrylic, rays: primary"},
	} {
		a := base
		if tc[0] == "  stack: [under]\n" {
			a = strings.ReplaceAll(base, tc[0], "")
		}
		if got := movedFrom(keysOf(t, a), keysOf(t, strings.ReplaceAll(base, tc[0], tc[1]))); got != (moved{}) {
			t.Errorf("default %s changes keys %+v", tc[1], got)
		}
	}
}

func TestPaintRefusals(t *testing.T) {
	const hand = "hands: [{name: h, kind: grid}]"
	for _, tc := range [][2]string{
		{hand + ", stack: [other]", "unknown stack hand"},
		{"hands: [{name: x, kind: ink}, {name: x, kind: oil}]", "duplicate hand"},
		{"hands: [{name: h, kind: crayon}]", "kind"},
		{"hands: [{name: h, kind: ink, rays: shadow}]", "rays"},
		{"hands: [{name: h, kind: watercolor, profile: {rim: 2}}]", "rim"},
		{"screen: {}", "screen"},
		{"screen: {view: voxel}", "view"},
		{"screen: {grain: {crystal: 0um}}", "positive"},
		{"screen: {grain: {crystal: 1mm}}", "crystal"},
		{"lens: [{min: [1, 0], max: [1, 1], extant: ray3d}]", "minimum"},
		{"lens: [{min: [0, 0], max: [1, 1], hand: nope}]", "unknown lens hand"},
		{"lens: [{min: [0, 0], max: [1, 1], extant: ray3d, stack: replace}]", "stacking needs a hand"},
		{"lens: [{min: [0, 0], max: [1, 1], extant: voxel}, {min: [0.2, 0.2], max: [0.4, 1], extant: ray3d}]", "overlap"},
		{hand + ", stack: [h,h,h,h,h,h,h,h], lens: [{min: [0,0], max: [1,1], hand: h}]", "eight"},
		{hand + ", mode: wire", "wire"},
		{hand + ", aperture: 1, focus: 2", "pinhole"},
	} {
		refused(t, still+"film: {"+tc[0]+"}\n", tc[1])
	}
	// A painting draws on the cpu or on gpu-native; on gpu-native, only
	// hands on the primary hit: the voxel extant, a screen and a lens
	// region still want the cpu.
	for _, gpu := range []string{"gpu", "gpu-native", "gpu-native-shadows"} {
		for _, spec := range []string{"extant: voxel", "screen: {view: sextants}", "lens: [{min: [0,0], max: [1,1], screen: {grain: {crystal: 0.8um}}}]"} {
			refused(t, still+"renderer: "+gpu+"\nfilm: {"+spec+"}\n", "cpu")
		}
	}
	for _, gpu := range []string{"gpu", "gpu-native-shadows"} {
		refused(t, still+"renderer: "+gpu+"\nfilm: {"+hand+"}\n", "cpu")
	}
	refused(t, still+"fastlight: on\n"+paintedFilm, "lighting shortcut")
}

// TestGPUNativePaintsHandsWithItsShortcuts is the anti-test of the
// refusals above: plain hands on gpu-native are taken, with fast light.
func TestGPUNativePaintsHandsWithItsShortcuts(t *testing.T) {
	const hand = "hands: [{name: h, kind: grid}]"
	for _, text := range []string{
		still + "renderer: gpu-native\nfilm: {" + hand + "}\n",
		still + "renderer: gpu-native\nfastlight: on\nfilm: {" + hand + "}\n",
	} {
		read(t, text)
	}
}

func TestBufferedScenePaintingOwnsRevisionAndRequiresJobHands(t *testing.T) {
	raw := func(scene string) []byte {
		return []byte(strings.Replace(bufferedSet, "scene:\n", "scene:\n  "+scene+"\n", 1))
	}
	path := t.TempDir() + "/set.yaml"
	j, err := StillFrom(path, raw("portals: [{thing: pane, front: {extant: voxel}}]"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(j.Canonical(), []byte(`"painting-revision":`)) {
		t.Fatal("scene-only painting omitted algorithm identity")
	}
	if _, err := j.With(Renderer("gpu-native")); err == nil {
		t.Fatal("scene-only job admitted GPU override")
	}
	for _, spec := range []string{"lamps: [{name: lantern, carries: {hand: wash}}]", "portals: [{thing: pane, back: {hand: wash}}]"} {
		_, err := StillFrom(path, raw(spec))
		if err == nil {
			t.Fatalf("accepted unresolved hand in %s", spec)
		}
		saying(t, err, "unknown hand", "wash")
	}
}
