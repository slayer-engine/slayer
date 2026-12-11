package named

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

func TestMosasaurRapLyricsUseTheVocalClock(t *testing.T) {
	const input = `[{"at":4.838245,"until":5.913068,"text":"EXTINCT!"},{"at":34.838,"until":35.91,"text":"EXTINCT!"}]`
	track, err := readRapLyrics(input)
	if err != nil {
		t.Fatal(err)
	}
	stroke := manufacture.MosasaurPectoralStroke
	if before, after := track.things(4.838244, stroke), track.things(5.913068, stroke); len(before)+len(after) != 0 {
		t.Fatal("lyrics escaped the exact cue interval")
	}
	onset, settle := track.things(4.838245, stroke), track.things(5.03, stroke)
	reprise := track.things(34.838, stroke)
	if len(onset) != 8 || len(settle) != len(onset) || len(reprise) != len(onset) {
		t.Fatal("a repeated cue dropped its glyphs")
	}
	for i, glyph := range onset {
		if glyph.Shape != settle[i].Shape || glyph.Shape != reprise[i].Shape || glyph.At(0) == settle[i].At(0) {
			t.Fatalf("glyph %d did not reuse its mesh while animating", i)
		}
	}
}

func TestMosasaurRapLyricsStayInTheUpperWaterAcrossCuts(t *testing.T) {
	const input = `[{"at":13.32,"until":31,"text":"FOUR FLIPPERS!\nONE GUEST LIST!"}]`
	track, err := readRapLyrics(input)
	if err != nil {
		t.Fatal(err)
	}
	const stroke = manufacture.MosasaurPectoralStroke
	for _, seconds := range []float64{13.32, 13.49, 25.72, 29.02, 29.06, 29.8, 30.001, 30.2} {
		eye, wide, _ := rapLyricEye(seconds, stroke)
		for _, part := range track.things(seconds, stroke) {
			bounds := part.Shape.Bounds()
			for _, x := range []float64{bounds.Min.X, bounds.Max.X} {
				for _, y := range []float64{bounds.Min.Y, bounds.Max.Y} {
					point := eye.In(part.At(0).Out(maths.V(x, y, 0)))
					half := -point.Z * math.Tan(wide/2)
					if x, y := point.X/half, point.Y/half; half <= 0 || math.Abs(x) > 1.12 || y < -.02 || y > .60 {
						t.Fatalf("lyric at %.3f projected outside the upper water: (%.3f, %.3f)", seconds, x, y)
					}
				}
			}
		}
	}
}

func TestMosasaurRapLyricsRejectInvalidCues(t *testing.T) {
	for _, invalid := range []string{
		`[]`, `[{"at":2,"until":1,"text":"NO"}]`,
		`[{"at":1,"until":2,"text":"A"},{"at":1.9,"until":3,"text":"B"}]`,
		`[{"at":1,"until":2,"text":"a\nb\nc"}]`,
	} {
		if _, err := readRapLyrics(invalid); err == nil {
			t.Errorf("accepted bad lyric input %s", invalid)
		}
	}
}
