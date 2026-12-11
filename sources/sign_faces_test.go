package sources_test

import (
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/slayer/sources"
)

// signScript is the script whose faces the test asks for.
const signScript = "simplified-chinese"

// The manufactory's sign scripts name their faces in sources.yaml, which
// sits above the manufactory, so the two are held together here. The
// Latin script has no faces of its own; the simplified script's faces
// are each a source sources.yaml pins, and a set may ask for it.
func TestTheFacesOfAScriptAreSourcesThatSourcesYamlPins(t *testing.T) {
	if got, err := manufacture.SignFaces("latin"); err != nil ||
		len(got) != 0 {
		t.Errorf("the Latin script has faces %v: %v", got, err)
	}
	keys, err := manufacture.SignFaces(signScript)
	if err != nil || len(keys) == 0 {
		t.Fatalf("the simplified script has faces %v: %v", keys, err)
	}
	list, err := sources.Read("../sources.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		source, found := list.Find(key)
		if !found || !source.Pinned() {
			t.Errorf("sources.yaml has no pinned source %s", key)
		}
	}
	if !slices.Contains(manufacture.SignScripts(), signScript) {
		t.Errorf("the scripts a set may ask for are %v",
			manufacture.SignScripts())
	}
}
