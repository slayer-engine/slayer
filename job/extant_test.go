package job

import "testing"

func TestRay3DKeepsTheJobsKeys(t *testing.T) {
	const anchored = heading + "scene: {named: fire, with: {example: &ray {extant: ray3d}}}\n"
	for _, pair := range [][2]string{
		{anchored, anchored + "film: *ray\n"},
		{still, still + "film: {hands: [], lens: [], stack: []}\n"},
		{still, still + "film: {extant: ray3d}\n"},
		{still + "film: {mode: light}\n", still + "film: {mode: light, extant: ray3d}\n"},
		{film + "film: {preset: 720, rays: 3}\n", film + "film: {extant: ray3d, preset: 720, rays: 3}\n"},
	} {
		if got := movedFrom(keysOf(t, pair[0]), keysOf(t, pair[1])); got != (moved{}) {
			t.Errorf("adding ray3d to %q moved keys: %+v", pair[0], got)
		}
	}
	if got := movedFrom(keysOf(t, still), keysOf(t, still+"film: {}\n")); got != (moved{true, true, true}) {
		t.Fatalf("an explicitly empty film lost its legacy identity: %+v", got)
	}
}

func TestFilmRefusesYAMLMergeKeys(t *testing.T) {
	refused(t, still+"film: {<<: {extant: ray3d}}\n", "keys must be explicit strings")
}

func TestFilmRefusesUnsupportedExtants(t *testing.T) {
	for _, value := range []string{"sextants", "Ray3D", "''", "null", "{}"} {
		refused(t, still+"film: {extant: "+value+"}\n", "extant", "ray3d")
	}
}
