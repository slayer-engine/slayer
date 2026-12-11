package generate

import (
	"context"
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// counting is a Pacer that counts its units and gives way after a number
// of them, with the error it is given, when there is one.
type counting struct {
	began, idled int
	after        int
	fail         error
}

// Begin counts a unit begun, and fails once the unit it is allowed are
// done.
func (pace *counting) Begin() error {
	if pace.fail != nil && pace.began >= pace.after {
		return pace.fail
	}
	pace.began++
	return nil
}

// Idle counts a unit ended.
func (pace *counting) Idle(context.Context) error {
	pace.idled++
	return nil
}

// Every step of the walk is a unit: each is begun and idled for, in
// pairs, and the walk takes many, not one for the whole.
func TestEveryStepOfTheWalkIsAPacedUnit(t *testing.T) {
	pace := &counting{}
	_, err := FindCoastPaced(context.Background(), pace, coastPlanet(),
		coastDetail, maths.XAxis, coastHeight)
	if err != nil {
		t.Fatal(err)
	}
	if pace.began != pace.idled || pace.began < minimumSteps {
		t.Errorf("%d steps begun and %d idled, of at least %d", pace.began,
			pace.idled, minimumSteps)
	}
}

// minimumSteps is fewer steps than any walk to a coast takes at the
// test's detail: one for the whole walk would be fewer.
const minimumSteps = 10

// Anti-test: pacing the walk does not move the cameras it finds.
func TestAPacedWalkFindsTheSameCameras(t *testing.T) {
	plain, err := FindCoast(coastPlanet(), coastDetail, maths.XAxis,
		coastHeight)
	if err != nil {
		t.Fatal(err)
	}
	paced, err := FindCoastPaced(context.Background(), &counting{},
		coastPlanet(), coastDetail, maths.XAxis, coastHeight)
	if err != nil || paced != plain {
		t.Errorf("paced cameras %v (%v), plain %v", paced, err, plain)
	}
}

// A pacer that refuses a unit ends the walk with its error, and the
// units begun are idled for.
func TestAPacerThatRefusesEndsTheWalk(t *testing.T) {
	refused := errors.New("no more")
	pace := &counting{after: minimumSteps, fail: refused}
	_, err := FindCoastPaced(context.Background(), pace, coastPlanet(),
		coastDetail, maths.XAxis, coastHeight)
	if !errors.Is(err, refused) {
		t.Errorf("the walk ended with %v, not the pacer's", err)
	}
	if pace.began != minimumSteps || pace.idled != minimumSteps {
		t.Errorf("%d units begun, %d idled, of %d allowed", pace.began,
			pace.idled, minimumSteps)
	}
}
