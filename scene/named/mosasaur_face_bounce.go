package named

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The Earth water route admits one scattering source. A small surface return
// stands in for the reflector used on a close-up and leaves the water source
// model and the performer’s shared materials alone.
func stageMosasaurFaceBounce(animal []thing.Thing) {
	finishes := make(map[*thing.Material]*thing.Material)
	for index := range animal {
		part := &animal[index]
		stock := part.Material
		if stock == nil || stock.Shine != nil {
			continue
		}
		if finish, ok := finishes[stock]; ok {
			part.Material = finish
			continue
		}
		bounce := mosasaurBounce{paint: stock.Texture, colour: stock.Colour}
		switch stock.Name {
		case "mosasaur sculpted exterior", "mosasaur skull skin":
			bounce.gain, bounce.mask = .22, true
		case "mosasaur jaw skin":
			bounce.gain, bounce.mask = .070, true
		case "mosasaur gular sling and cheek lining":
			bounce.gain = .052
		case "mosasaur tongue":
			bounce.gain = .28
		case "mosasaur tooth enamel", "mosasaur lower tooth enamel":
			bounce.gain = .22
		case "mosasaur cornea":
			bounce.gain = 1.12
		default:
			continue
		}
		finish := *stock
		finish.Shine = bounce
		finishes[stock] = &finish
		part.Material = &finish
	}
}

type mosasaurBounce struct {
	paint  texture.Texture
	colour maths.Light
	gain   float64
	mask   bool
}

// At returns the warm mouth-bounce emissive tint at rest point.
func (bounce mosasaurBounce) At(point maths.Vec) maths.Light {
	strength := bounce.gain
	if bounce.mask {
		strength *= maths.Smooth(2.7, 3.65, point.X)
	}
	if strength <= 0 {
		return maths.Light{}
	}
	paint := bounce.colour
	if bounce.paint != nil {
		paint = bounce.paint.At(point)
	}
	return paint.Times(maths.RGB(1, .84, .69)).Scale(strength)
}
