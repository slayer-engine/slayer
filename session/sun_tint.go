package session

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

// tintedSun filters the direct lamp; the existing fill remains unchanged.
func tintedSun(sun set.Sun, power float64) maths.Light {
	red, green, blue := sun.Tint()
	return maths.RGB(red, green, blue).Scale(power)
}
