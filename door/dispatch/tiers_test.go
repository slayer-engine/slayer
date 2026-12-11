package dispatch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig"
)

// declaredTiers is tiers as the settings file declares them.
type declaredTiers = []slayerconfig.DispatchTier

// declared is one tier as the settings file declares it.
func declared(name string, from int,
	kinds ...string) slayerconfig.DispatchTier {
	return slayerconfig.DispatchTier{Name: name,
		Model: []string{"ollama", name + "-model"}, From: from,
		Kinds: kinds}
}

// settingsOf is settings holding the tiers.
func settingsOf(tiers declaredTiers) slayerconfig.Settings {
	return slayerconfig.Settings{DispatchTiers: tiers}
}

func TestNoTiersInTheSettingsGiveTheDefaultThree(t *testing.T) {
	tiers, err := TiersFrom(slayerconfig.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tier := range tiers {
		names = append(names, tier.Name)
	}
	if strings.Join(names, " ") != "small middle large" {
		t.Errorf("the default tiers are %v", names)
	}
	if err := CheckTiers(tiers); err != nil {
		t.Errorf("the default tiers are refused: %v", err)
	}
}

func TestTheDefaultTiersTakeWhatTheyAreFor(t *testing.T) {
	tiers := DefaultTiers()
	cases := map[Kind]string{KindCamera: "small", KindFilm: "small",
		KindObjectMove: "middle", KindCompose: "large"}
	for kind, want := range cases {
		if got := Choose(tiers, kind, nothing).Name; got != want {
			t.Errorf("%s at score 0 went to %s, not %s", kind, got, want)
		}
	}
}

func TestTiersAreReadFromTheSettings(t *testing.T) {
	tiers, err := TiersFrom(settingsOf(declaredTiers{
		declared("tiny", 0, "film", "camera"),
		declared("big", 5, "object-move", "compose", "camera")}))
	if err != nil {
		t.Fatal(err)
	}
	if len(tiers) != 2 || tiers[1].Provider != "ollama" ||
		tiers[1].Model != "big-model" || tiers[1].From != 5 ||
		!tiers[1].takes(KindCamera) {
		t.Errorf("the tiers read are %+v", tiers)
	}
}

func TestTiersAreReadFromASettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	text := "dispatch-tier low\n  model ollama qwen3:0.6b\n  from 0\n" +
		"  kinds film camera\ndispatch-tier high\n" +
		"  model ollama qwen3:14b\n  from 9\n" +
		"  kinds object-move compose\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	settings, _, err := slayerconfig.Read()
	if err != nil {
		t.Fatal(err)
	}
	tiers, err := TiersFrom(settings)
	if err != nil || len(tiers) != 2 || tiers[1].Name != "high" ||
		tiers[1].Model != "qwen3:14b" || tiers[1].From != 9 {
		t.Errorf("got %+v, %v", tiers, err)
	}
}

func TestTheDefaultModelsAreSmallOllamaAndLargeBonsaiAndMiddleNone(
	t *testing.T) {
	tiers := DefaultTiers()
	if tiers[0].Provider != "ollama" || tiers[0].Model != "qwen3:0.6b" {
		t.Errorf("small is %s/%s", tiers[0].Provider, tiers[0].Model)
	}
	if tiers[1].Provider != "" || tiers[1].Model != "" {
		t.Errorf("middle has a model: %+v", tiers[1])
	}
	if tiers[2].Provider != "bonsai" || tiers[2].Model !=
		"Ternary-Bonsai-27B-Abliterated-LowDeg-Q2_0.gguf" {
		t.Errorf("large is %s/%s", tiers[2].Provider, tiers[2].Model)
	}
}

func TestATierWithNoModelIsAnsweredByTheNextUpThatHasOne(t *testing.T) {
	tiers := DefaultTiers()
	for wanted, want := range map[string]string{"small": "small",
		"middle": "large", "large": "large"} {
		got, err := Answer(tiers, wanted)
		if err != nil || got.Name != want {
			t.Errorf("%s is answered by %q, %v, not %s", wanted,
				got.Name, err, want)
		}
	}
}

// anti-test of TestATierWithNoModelIsAnsweredByTheNextUpThatHasOne
func TestAnswerIsRefusedWhereNothingAtOrAboveHasAModel(t *testing.T) {
	tiers := DefaultTiers()
	tiers[2].Provider, tiers[2].Model = "", ""
	if _, err := Answer(tiers, "middle"); err == nil {
		t.Error("a tier with no model above was found")
	}
	if got, err := Answer(tiers, "small"); err != nil ||
		got.Name != "small" {
		t.Errorf("small, which has a model, gave %q, %v", got.Name, err)
	}
	if _, err := Answer(DefaultTiers(), "huge"); err == nil {
		t.Error("a tier that is not there was accepted")
	}
}

func TestATierDeclaredWithNoModelLineHasNone(t *testing.T) {
	tiers := goodTiers()
	tiers[0].Model = nil
	got, err := TiersFrom(settingsOf(tiers))
	if err != nil || got[0].answers() || !got[1].answers() {
		t.Errorf("got %+v, %v", got, err)
	}
}

// anti-test of TestATierDeclaredWithNoModelLineHasNone
func TestTiersThatHaveNoModelAtAllAreRefused(t *testing.T) {
	tiers := goodTiers()
	tiers[0].Model, tiers[1].Model = nil, nil
	if got, err := TiersFrom(settingsOf(tiers)); err == nil || got != nil {
		t.Errorf("tiers with no model were accepted: %+v", got)
	}
}

// goodTiers is two tiers that are accepted, for a refusal to break.
func goodTiers() declaredTiers {
	return declaredTiers{declared("a", 0, "film", "camera"),
		declared("b", 4, "object-move", "compose")}
}

// anti-test of TestTiersAreReadFromTheSettings
func TestBadTiersAreRefused(t *testing.T) {
	if _, err := TiersFrom(settingsOf(goodTiers())); err != nil {
		t.Fatalf("the tiers the refusals start from are refused: %v", err)
	}
	changes := map[string]func(declaredTiers) declaredTiers{
		"the first band is not nothing": func(t declaredTiers) declaredTiers {
			t[0].From = 2
			return t
		},
		"a band equal to the one below": func(t declaredTiers) declaredTiers {
			t[1].From = 0
			return t
		},
		"a band not above the one before": func(t declaredTiers) declaredTiers {
			return append(t, declared("c", 2, "film"))
		},
		"a negative band": func(t declaredTiers) declaredTiers {
			t[1].From = -3
			return t
		},
		"a name used twice": func(t declaredTiers) declaredTiers {
			t[1].Name = "a"
			return t
		},
		"no tier with a model": func(t declaredTiers) declaredTiers {
			t[0].Model = nil
			t[1].Model = nil
			return t
		},
		"a model with an empty id": func(t declaredTiers) declaredTiers {
			t[1].Model = []string{"ollama", ""}
			return t
		},
		"a kind that is not one": func(t declaredTiers) declaredTiers {
			t[1].Kinds = []string{"sculpt"}
			return t
		},
		"a tier that takes nothing": func(t declaredTiers) declaredTiers {
			t[1].Kinds = nil
			return t
		},
		"a kind no tier takes": func(t declaredTiers) declaredTiers {
			t[1].Kinds = []string{"object-move"}
			return t
		},
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			got, err := TiersFrom(settingsOf(change(goodTiers())))
			if err == nil || got != nil {
				t.Errorf("accepted %s: %+v", name, got)
			}
		})
	}
}

func TestAScoreGoesToTheFirstTierAtOrAboveItsBandThatTakesTheKind(
	t *testing.T) {
	tiers := DefaultTiers()
	cases := []struct {
		kind  Kind
		score int
		want  string
	}{
		{KindObjectMove, 7, "middle"},
		{KindObjectMove, middleFrom, "middle"},
		{KindObjectMove, largeFrom, "large"},
		{KindCamera, middleFrom - one, "small"},
		{KindCamera, middleFrom, "large"},
		{KindCompose, nothing, "large"},
		{KindUnknown, nothing, "large"},
	}
	for _, each := range cases {
		got := Choose(tiers, each.kind, each.score).Name
		if got != each.want {
			t.Errorf("%s at %d went to %s, not %s", each.kind, each.score,
				got, each.want)
		}
	}
}
