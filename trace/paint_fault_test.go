package trace

import (
	"errors"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A hand whose deposit is refused fails the render with an error that says
// which hand, what was wrong and by how much, so a refusal at full size
// can be found without drawing it again.
func TestARefusedDepositNamesItsHandAndItsValue(t *testing.T) {
	w := thing.NewWorld()
	w.Add(thing.Thing{Shape: shape.Plane{}, Material: &thing.Material{Colour: maths.Grey(.5)}})
	w.Lamp(film.Flood{Strength: maths.Grey(1)})
	past := maths.RGB(1.000000000001, .5, .5)
	conf := Paint{Stack: []HandID{1}, Hands: []HandSpec{
		{Name: "wash", Hand: lampProofFilm{colour: past, cover: .5}}}}
	req := PaintRequest{World: w, Eye: lookingAt(maths.V(0, 3, 4), maths.Vec{}),
		Size: image.Pt(8, 6), RaysPerSide: 1}
	_, err := RenderPaint(t.Context(), req, conf)
	if !errors.Is(err, errInvalidPaint) {
		t.Fatalf("a reflectance past one was drawn: %v", err)
	}
	for _, said := range []string{`"wash"`, "reflectance", "1.000000000001", "surface 1"} {
		if !strings.Contains(err.Error(), said) {
			t.Errorf("the error %q does not say %s", err, said)
		}
	}
}

func TestEveryDepositFaultIsNamed(t *testing.T) {
	sound := Deposit{Reflectance: maths.Grey(.5), Cover: .5}
	if why := sound.fault(); why != "" {
		t.Fatalf("a sound deposit is refused: %s", why)
	}
	for field, change := range map[string]func(*Deposit){
		"cover":       func(d *Deposit) { d.Cover = 1.5 },
		"reflectance": func(d *Deposit) { d.Reflectance.G = -.1 },
		"absorption":  func(d *Deposit) { d.Absorption.B = -1 },
		"scatter":     func(d *Deposit) { d.Scatter.R = -1 },
		"thickness":   func(d *Deposit) { d.Thickness = -1 },
		"height":      func(d *Deposit) { d.Height = -1 },
		"normal":      func(d *Deposit) { d.Normal.X = math.Inf(1) },
		"glow":        func(d *Deposit) { d.Glow.Alpha = 2 },
	} {
		faulty := sound
		change(&faulty)
		if why := faulty.fault(); !strings.Contains(why, field) {
			t.Errorf("a bad %s is refused as %q", field, why)
		}
	}
}

func TestTheFirstRefusalIsTheOneKept(t *testing.T) {
	var paint preparedPaint
	paint.refuse("first")
	paint.refuse("second")
	if why := paint.fault.Load(); why == nil || *why != "first" {
		t.Fatalf("kept %v", why)
	}
}
