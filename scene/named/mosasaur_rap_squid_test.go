package named

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

func TestRapMolluscsSharePreparedShapesAndStayBehindTheChase(t *testing.T) {
	stock := map[shape.Shape]bool{}
	builds := 0
	build := func(phase float64, seed uint64) ([]thing.Thing, error) {
		builds++
		mesh := &shape.Sphere{Radius: .18 + phase*.005}
		stock[mesh] = true
		return []thing.Thing{{Shape: mesh, Motion: thing.Still(maths.Local())}}, nil
	}
	move, err := stageRapMolluscs(build, build)
	if err != nil {
		t.Fatal(err)
	}
	first, err := move(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 38 || builds != 13 {
		t.Fatalf("prepared %d prototypes for %d actors, want 13 and 38", builds, len(first))
	}
	for _, second := range []float64{2, 17, 29.0185625, 29.197145833, 29.822145833, 45} {
		parts, err := move(time.Duration(second * float64(time.Second)))
		if err != nil || len(parts) != len(first) || builds != 13 {
			t.Fatalf("at %.2f s got %d parts, %d builds, %v", second, len(parts), builds, err)
		}
		moving := 0
		for index, part := range parts {
			if !stock[part.Shape] {
				t.Fatal("an actor lost its shared phase shape")
			}
			centre := part.At(0).Origin
			if centre.Z > 252.2 || centre.Y > -6.6 {
				t.Fatalf("mollusc %d reached the chase lane at %.2f s: %v", index, second, centre)
			}
			if centre.Sub(first[index].At(0).Origin).Len() > .08 {
				moving++
			}
		}
		if moving < 30 {
			t.Fatalf("only %d molluscs changed position at %.2f s", moving, second)
		}
	}
}

func TestRapMolluscChorusMatchesTheVocalPeaks(t *testing.T) {
	for _, cue := range rapMolluscCues {
		for voice := range 2 {
			want := float64((cue.voices >> voice) & 1)
			if got := rapMolluscAction(cue.peak/48_000, voice); math.Abs(got-want) > 1e-10 {
				t.Fatalf("voice %c at %.6f s has action %.3f, want %.0f",
					'A'+voice, cue.peak/48_000, got, want)
			}
		}
	}
	for _, second := range []float64{28.88, 29.26, 29.70, 30.16} {
		if a, b := rapMolluscAction(second, 0), rapMolluscAction(second, 1); a != 0 || b != 0 {
			t.Fatalf("molluscs are performing outside the vocal cues at %.3f", second)
		}
	}
}

func TestRapMolluscChorusStaysInsideTheInsert(t *testing.T) {
	eye, wide := mosasaurRapChorusCamera()
	for _, shell := range rapChorusShells {
		axis := shell.heading.Unit()
		for _, end := range []float64{-4.5, 0, 4.5} {
			local := eye.In(shell.centre.Add(axis.Scale(end)))
			half := -local.Z * math.Tan(wide/2)
			x, y := .5+.5*local.X/half, .5-.5*(16./9)*local.Y/half
			if x < .08 || x > .92 || y < .42 || y > .78 {
				t.Fatalf("shell projects to (%.3f, %.3f) in the chorus", x, y)
			}
		}
	}
}

func TestRapMolluscChorusStagesNativeGeometry(t *testing.T) {
	move, err := stageMosasaurRapMolluscs()
	if err != nil {
		t.Fatal(err)
	}
	parts, err := move(29*time.Second + 822*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 152 {
		t.Fatalf("got %d native parts, want 38 animals with four parts each", len(parts))
	}
	shells := 0
	for _, part := range parts {
		if part.Material.Name == "straight-shell cephalopod, banded shell" {
			shells++
		}
	}
	if shells != 2 {
		t.Fatalf("got %d painted shells, want a pair", shells)
	}
}
