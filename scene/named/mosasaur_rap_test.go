package named

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture"
)

func TestMosasaurRapHoldsExactClosures(t *testing.T) {
	track, err := readMosasaurRapTrack(`[
		{"at":0},
		{"at":0.5,"gape":0.84,"round":0.7,"accent":1},
		{"at":0.6},
		{"at":0.65},
		{"at":0.7,"gape":0.4,"reach":0.8,"lift":0.9},
		{"at":0.8}
	]`)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []float64{0, .6, .625, .65, .8, 45} {
		pose := poseMosasaurRap(manufacture.MosasaurSkinPose{Gape: .2}, track, at)
		if pose.Gape != 0 || pose.Speech != (manufacture.MosasaurSpeechPose{}) {
			t.Errorf("%.3fs: rest must close before the skull gesture, got %+v", at, pose)
		}
	}
	round := poseMosasaurRap(manufacture.MosasaurSkinPose{}, track, .5)
	tongue := poseMosasaurRap(manufacture.MosasaurSkinPose{}, track, .7)
	if round.Gape != .84 || round.Speech != (manufacture.MosasaurSpeechPose{}) {
		t.Fatalf("vowel must use the jaw alone; got %v", round)
	}
	if math.Abs(tongue.Speech.TongueReach-.36) > 1e-9 || math.Abs(tongue.Speech.TongueLift-.495) > 1e-9 || tongue.Speech.Exaggeration != 0 {
		t.Fatalf("tongue contact must stay restrained; got %v", tongue)
	}
}

func TestMosasaurRapRefusesBadCues(t *testing.T) {
	for _, data := range []string{
		`null`, `[{"at":0}]`, `[{"at":0},{"at":0}]`,
		`[{"at":0},{"at":1,"gape":0.9}]`, `[{"at":0},{"at":1,"lift":1.1}]`,
		`[{"at":0},{"at":1,"typo":0.5}]`, `[{"at":0},{"at":1}] []`,
	} {
		if _, err := readMosasaurRapTrack(data); err == nil {
			t.Errorf("accepted %s", data)
		}
	}
}

func TestMosasaurRapSwimWithinReefCorridor(t *testing.T) {
	for frame := 0; frame <= 45*24; frame++ {
		at := float64(frame) / 24
		stroke := manufacture.MosasaurPectoralStroke
		centre, heading, steer := mosasaurRapSwim(at, rapStrokePhase(at, stroke))
		eye, fov, dist := rapLyricEye(at, stroke)
		forward := heading.In(rapQuarryCentre(at).Sub(centre))
		if centre.X < 190 || centre.X > 215 || centre.Z < 254 || centre.Z > 260 ||
			eye.Origin.Y >= -1 || eye.Origin.Y < -8 || math.Abs(steer) > 1 || dist < 3 ||
			fov < .55 || fov > 74*maths.Degree || forward.X < 5.5 {
			t.Fatalf("%.3fs: centre %v, eye %v, steer %v, field %v", at, centre, eye, steer, fov)
		}
	}
}
