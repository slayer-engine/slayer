package set

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/framing"
	"github.com/slayer-engine/scrith/maths"
	yaml "gopkg.in/yaml.v3"
)

// FaceCamera describes a named camera that follows a native human's face.
type FaceCamera struct {
	World, Subject                     string
	View                               framing.View
	MinSpan, MaxAngle, VisibleFraction float64
	Wide                               float64
}

// FaceCamera returns the framing intent for this camera, if there is one.
// An empty name selects the first authored camera.
func (s Set) FaceCamera(name string) (FaceCamera, bool) {
	for _, shot := range s.cameras {
		if name == "" || name == shot.name {
			if shot.face == nil {
				return FaceCamera{}, false
			}
			fit := *shot.face
			fit.Wide = shot.wide * maths.Degree
			return fit, true
		}
	}
	return FaceCamera{}, false
}

// faceCamera reads the v2 bioform camera fitting request and defaults to the front view.
func (reading reader) faceCamera(shot *camera) step {
	return reading.onlyTwo(func(_, value *yaml.Node) error {
		fit := FaceCamera{View: framing.Front}
		var view string
		err := reading.keys(value, map[string]step{
			"world":                reading.text(&fit.World),
			"subject":              reading.text(&fit.Subject),
			"view":                 reading.word(&view, string(framing.Front), string(framing.ThreeQuarter), string(framing.Profile)),
			"min_span":             reading.number(&fit.MinSpan, math.SmallestNonzeroFloat64, math.MaxFloat64),
			"max_angle":            reading.number(&fit.MaxAngle, 0, 90),
			"min_visible_fraction": reading.number(&fit.VisibleFraction, 0, 1),
		}, nil)
		if err != nil {
			return err
		}
		if err := reading.all(value, "a face camera", "world", "subject", "min_span", "max_angle"); err != nil {
			return err
		}
		if view != "" {
			fit.View = framing.View(view)
		}
		fit.MaxAngle *= maths.Degree
		if fit.MaxAngle <= 0 {
			return reading.refuse(value, "face camera max_angle must be positive")
		}
		shot.face = &fit
		return nil
	})
}
