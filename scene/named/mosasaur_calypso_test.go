package named

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
)

func TestMosasaurCalypsoShapesItsHeldNotesAndClosesInTheRests(t *testing.T) {
	for _, at := range []float64{0, 29. / 12, 2.46, 3.76, 53. / 12, 4.47, 6.1, 8} {
		pose := mosasaurCalypso(manufacture.MosasaurSkinPose{}, at)
		if pose.Gape != 0 || pose.Speech != (manufacture.MosasaurSpeechPose{}) {
			t.Errorf("jaw should be shut at %.2f s: %+v", at, pose)
		}
	}
	for _, at := range []float64{2.34, 2.61, 3.08, 4.35, 4.54, 5.15} {
		if mouth := calypsoMouthAt(at); mouth.gape <= .19 {
			t.Errorf("Rondo syllable should be voiced at %.2f s: %+v", at, mouth)
		}
	}
	if pose := mosasaurCalypso(manufacture.MosasaurSkinPose{}, 5.12); pose.Gape < .70 || pose.Gape > .90 || pose.HeadPitch < .09 {
		t.Fatalf("the held punchline lost its large jaw and head gesture: %+v", pose)
	}
	consonant := calypsoMouthAt(2.77)
	hold := calypsoMouthAt(3.08)
	if consonant.lift <= hold.lift || hold.spread <= consonant.spread {
		t.Fatal("the tongue and lip pose do not change from consonant into sustained vowel")
	}
}

func TestMosasaurCalypsoUsesRearTrimInBothTurns(t *testing.T) {
	const steer = .62
	if out, back := calypsoSteering(1.55, steer), calypsoSteering(6.9, steer); out < .6 || back > -.6 {
		t.Fatalf("rear paddle trim should reverse between turns: %g, %g", out, back)
	}
	if calypsoSteering(4, steer) != 0 {
		t.Fatal("rear paddles steer during the straight middle of the performance")
	}
}
