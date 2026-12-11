package dispatch

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is a file of the package's testdata, as a Source.
func fixture(t *testing.T, name string) Source {
	t.Helper()
	path := filepath.Join("testdata", name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return Source{Name: path, Raw: raw}
}

// fixtureCheck is a check over the testdata with the default words and
// tiers.
func fixtureCheck(t *testing.T, cases ...string) Check {
	t.Helper()
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	check := Check{Words: words, Tiers: DefaultTiers(),
		Scene: fixture(t, "scene.yaml")}
	for _, name := range cases {
		check.Cases = append(check.Cases, fixture(t, name))
	}
	return check
}

func TestTheCheckSaysEachCaseAndEachTier(t *testing.T) {
	check := fixtureCheck(t, "cases.json", "moves.jsonl")
	var out bytes.Buffer
	if err := check.Run(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"portrait", "expected=film ", "quantities=3 directions=0 " +
			"objects=0",
		"west-down", "expected=film+camera",
		"quantities=5 directions=2 objects=1 back=false",
		"score=10  tier=small",
		"add-a-cube", "compose", "score=9", "tier=large",
		"move-it-again", "back=true", "score=6",
		"tier=middle answered=large",
		"instrument-bench-O2-left-0.5", "expected=object-move",
		"objects=1 back=false score=7",
		"6 cases",
		"small    ollama/qwen3:0.6b from 0: 2 cases wanted, scores 4 to 10",
		"middle   (no model) from 12: 3 cases wanted, scores 6 to 7",
		"large    bonsai/Ternary-Bonsai-27B-Abliterated-LowDeg-Q2_0.gguf " +
			"from 24: 1 cases wanted, scores 9 to 9",
		"kind agrees with the expected edit: 3 of 3 cases that carry one",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report does not hold %q:\n%s", want, out.String())
		}
	}
}

func TestACaseSceneAndCatalogueAreUsedInPlaceOfTheRunsScene(t *testing.T) {
	check := fixtureCheck(t, "moves.jsonl")
	check.Scene = Source{}
	var out bytes.Buffer
	if err := check.Run(&out); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "objects=1") != 2 {
		t.Errorf("each move names one object of its own scene:\n%s",
			out.String())
	}
}

func TestExpectMarksAndCountsTheCasesThatMissed(t *testing.T) {
	check := fixtureCheck(t, "cases.json")
	check.Expect = "small"
	var out bytes.Buffer
	err := check.Run(&out)
	if err == nil || !strings.Contains(err.Error(), "2 of 4") {
		t.Errorf("two of four cases missed, and the error is %v", err)
	}
	if strings.Count(out.String(), "MISSED, wanted small") != 2 {
		t.Errorf("the misses are not marked:\n%s", out.String())
	}
}

// anti-test of TestExpectMarksAndCountsTheCasesThatMissed
func TestExpectOfTheRightTierMarksNothing(t *testing.T) {
	check := fixtureCheck(t, "moves.jsonl")
	check.Expect = "middle"
	var out bytes.Buffer
	if err := check.Run(&out); err != nil {
		t.Errorf("every move landed on middle, and got %v", err)
	}
	if strings.Contains(out.String(), "MISSED") {
		t.Errorf("a case was marked:\n%s", out.String())
	}
}

// anti-test of TestTheCheckSaysEachCaseAndEachTier
func TestTheCheckRefusesWhatItCannotRead(t *testing.T) {
	broken := map[string]func(*Check){
		"cases that are not JSON": func(check *Check) {
			check.Cases = []Source{{Name: "bad", Raw: []byte("not json")}}
		},
		"a scene with a key the reader does not know": func(check *Check) {
			check.Scene.Raw = []byte("scene: {name: x, colour: red}\n")
		},
		"tiers that cannot be chosen between": func(check *Check) {
			check.Tiers = nil
		},
	}
	for name, spoil := range broken {
		t.Run(name, func(t *testing.T) {
			check := fixtureCheck(t, "cases.json")
			spoil(&check)
			var out bytes.Buffer
			if err := check.Run(&out); err == nil {
				t.Errorf("accepted %s", name)
			}
			if out.Len() != 0 {
				t.Errorf("a refused run wrote %q", out.String())
			}
		})
	}
}

func TestACheckWritesNothingToDisk(t *testing.T) {
	check := fixtureCheck(t, "cases.json")
	folder := t.TempDir()
	t.Chdir(folder)
	var out bytes.Buffer
	if err := check.Run(&out); err != nil {
		t.Fatal(err)
	}
	left, err := os.ReadDir(folder)
	if err != nil || len(left) != 0 {
		t.Errorf("the check left %v, %v", left, err)
	}
}
