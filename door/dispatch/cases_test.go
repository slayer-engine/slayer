package dispatch

import "testing"

func TestCasesAreReadFromAnArrayAndFromLines(t *testing.T) {
	array := `[{"id":"a","request":"one"},{"id":"b","request":"two"}]`
	lines := "{\"id\":\"a\",\"request\":\"one\"}\n\n" +
		"{\"id\":\"b\",\"request\":\"two\",\"extra\":[1]}\n"
	for name, text := range map[string]string{"array": array,
		"lines": lines} {
		cases, err := ReadCases(name, []byte(text))
		if err != nil || len(cases) != 2 || cases[1].ID != "b" ||
			cases[1].Request != "two" {
			t.Errorf("%s: got %+v, %v", name, cases, err)
		}
	}
}

// anti-test of TestCasesAreReadFromAnArrayAndFromLines
func TestCasesThatAreNotJSONAreRefusedByName(t *testing.T) {
	for _, text := range []string{"[{\"id\":", "{\"id\":\"a\"} nonsense",
		"just words"} {
		if _, err := ReadCases("cases.json", []byte(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestTheRequestIsTheFirstUserMessageWhenThereIsNone(t *testing.T) {
	text := `{"id":"a","messages":[{"role":"system","content":"rules"},` +
		`{"role":"user","content":"Move it."},` +
		`{"role":"assistant","content":"{}"}]}`
	cases, err := ReadCases("chat.jsonl", []byte(text))
	if err != nil || len(cases) != 1 || cases[0].words() != "Move it." {
		t.Fatalf("got %+v, %v", cases, err)
	}
	cases[0].Request = "Said outright."
	if cases[0].words() != "Said outright." {
		t.Error("a request given was not taken over the chat")
	}
}

func TestTheExpectedKindsAreWhatTheEditChanges(t *testing.T) {
	front := Scene{At: []float64{0, -10, 1}, LookAt: []float64{0, 0, 1}}
	cases := map[string][]Kind{
		`{"expected":{"width":9,"height":9,"rays":1,` +
			`"at":[0,-10,1],"look_at":[0,0,1]}}`: {KindFilm},
		`{"expected":{"width":9,"at":[2,-10,1],"look_at":[0,0,1]}}`: {
			KindFilm, KindCamera},
		`{"expected":{"at":[0,-10,1],"look_at":[0,0,1.5]}}`: {KindCamera},
		`{"action":{"object_id":"O1"},"expected":{"scene":{}}}`: {
			KindObjectMove},
		`{"request":"x"}`:                     {},
		`{"expected":{"scene":{"name":"y"}}}`: {},
	}
	for text, want := range cases {
		found, err := ReadCases("expect", []byte(text))
		if err != nil || len(found) != 1 {
			t.Fatalf("%s: %v", text, err)
		}
		got := found[0].expectedKinds(front)
		if len(got) != len(want) || (len(got) > 0 && got[0] != want[0]) ||
			(len(got) > 1 && got[1] != want[1]) {
			t.Errorf("%s: got %v, want %v", text, got, want)
		}
	}
}

func TestACaseAgreesWithAnyKindWhenItHasNoExpectedEdit(t *testing.T) {
	bare := Result{Decision: Decision{Features: Features{Kind: KindCompose}}}
	if !bare.agrees() {
		t.Error("a case with no expected edit disagreed")
	}
	wrong := Result{Expected: []Kind{KindFilm},
		Decision: Decision{Features: Features{Kind: KindObjectMove}}}
	if wrong.agrees() {
		t.Error("a move agreed with a film edit")
	}
}

func TestASceneFileGivesItsObjectsInOrder(t *testing.T) {
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := words.SceneFromYAML("scene.yaml",
		fixture(t, "scene.yaml").Raw)
	if err != nil {
		t.Fatal(err)
	}
	want := []Object{{Name: "ball"}, {ID: "house", Name: "the box"}}
	if len(scene.Objects) != len(want) {
		t.Fatalf("the objects are %+v", scene.Objects)
	}
	for place, object := range want {
		if scene.Objects[place] != object {
			t.Errorf("object %d is %+v, not %+v", place,
				scene.Objects[place], object)
		}
	}
}

// anti-test of TestASceneFileGivesItsObjectsInOrder
func TestTheSkippedSectionsHoldNoObjects(t *testing.T) {
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := words.SceneFromYAML("scene.yaml",
		fixture(t, "scene.yaml").Raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, object := range scene.Objects {
		if object.Name == "clay" || object.Name == "horizon" {
			t.Errorf("%q, from a section with no objects, is one",
				object.Name)
		}
	}
}
