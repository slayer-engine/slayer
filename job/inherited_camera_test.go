package job

import (
	"strings"
	"testing"
	"time"
)

// TestStillCameraRecipePreservesThePath moves a timed camera into the
// editor's set and verifies the path without borrowing the source paths.
func TestStillCameraRecipePreservesThePath(t *testing.T) {
	const at = "at: {value: 0.75, unit: s}\n"
	authored := read(t, still+pathCamera+at+"outputs: {picture: original.png}\n")
	recipe, err := authored.StillCameraRecipe()
	if err != nil {
		t.Fatal(err)
	}
	rayRecipe, err := read(t, still+pathCamera+at+"film: {extant: ray3d}\n").StillCameraRecipe()
	if err != nil || rayRecipe != recipe {
		t.Fatalf("naming ray3d changed the camera recipe: %q, %v", rayRecipe, err)
	}
	if strings.Contains(recipe, "moonlake.yaml") || strings.Contains(recipe, "original.png") {
		t.Fatalf("the camera recipe contains paths from the source job: %s", recipe)
	}
	editor := read(t, heading+"scene: {set: edited.yaml}\n")
	got, err := editor.With(StillCamera(recipe))
	if err != nil {
		t.Fatal(err)
	}
	edited, _ := editor.Scene().Set()
	retained, setBased := got.Scene().Set()
	if !setBased || retained != edited {
		t.Fatal("borrowing the camera replaced the edited set")
	}
	moment, named := got.Clock().At()
	if !named || moment != 750*time.Millisecond {
		t.Fatalf("camera time = %v (%t), want 750 ms", moment, named)
	}
	camera, has := got.Camera()
	path, moving := camera.Path()
	if !has || !moving {
		t.Fatal("borrowing the camera lost its path")
	}
	eye, err := path.At(moment)
	if err != nil || eye.Origin.Z != 4.5 {
		t.Fatalf("borrowed eye = %v, %v, want z = 4.5", eye, err)
	}
}

// TestStillCameraRecipeRefusesJobSpecificSettings checks that authoring
// cannot silently omit authored settings needed by the original camera.
func TestStillCameraRecipeRefusesJobSpecificSettings(t *testing.T) {
	for _, example := range []struct {
		name, text, reason string
	}{
		{"no path", still, "still job referencing a set"},
		{"film clock", film + pathCamera, "still job referencing a set"},
		{"render backend", still + pathCamera + "renderer: cpu\n", `"renderer" setting`},
		{"film size", still + pathCamera + "film: {width: 640}\n", "own film settings"},
		{"film size with ray3d", still + pathCamera + "film: {width: 640, extant: ray3d}\n", "own film settings"},
	} {
		t.Run(example.name, func(t *testing.T) {
			got, err := read(t, example.text).StillCameraRecipe()
			if got != "" || err == nil || !strings.Contains(err.Error(), example.reason) {
				t.Fatalf("recipe = %q, %v, want refusal mentioning %q", got, err, example.reason)
			}
		})
	}
}

// TestStillCameraRejectsConflictingOrMalformedRecipes keeps the editor's
// camera and time from being overwritten by an incomplete recipe.
func TestStillCameraRejectsConflictingOrMalformedRecipes(t *testing.T) {
	authored := read(t, still+pathCamera)
	valid, err := authored.StillCameraRecipe()
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range []struct {
		name, base, recipe, reason string
	}{
		{"second camera", still + pathCamera, valid, "no other camera or time override"},
		{"second time", still + "at: {value: 1, unit: s}\n", valid, "no other camera or time override"},
		{"unknown field", still, `{"extra":true}`, "unknown field"},
		{"trailing document", still, valid + "{}", "one recipe containing a camera path"},
		{"named camera", still, `{"camera":{"name":"rim"}}`, "one recipe containing a camera path"},
		{"oversized", still, strings.Repeat(" ", maxStillCameraRecipe+1), "recipe is too large"},
	} {
		t.Run(example.name, func(t *testing.T) {
			_, err := read(t, example.base).With(StillCamera(example.recipe))
			if err == nil || !strings.Contains(err.Error(), example.reason) {
				t.Fatalf("camera recipe gave %v, want refusal mentioning %q", err, example.reason)
			}
		})
	}
}
