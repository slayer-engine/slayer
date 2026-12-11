package set

import (
	"github.com/slayer-engine/manufactory/manufacture"
	yaml "gopkg.in/yaml.v3"
)

// wisteriaKind is the kind a recipe's canopy grows.
const wisteriaKind = "japanese-wisteria"

// mostCanopyReading is the most a canopy's length, width, height or
// trunks may be read as; the manufactory refuses past its own most.
const mostCanopyReading = 1e4

// canopyAsk is what a wisteria recipe's canopy says, as read: its length,
// width and height in metres, how many trunks stand along each side, or
// nought for the manufactory's default, and whether it hangs from a
// structure of the set's.
type canopyAsk struct {
	length, width, height, trunks float64
	hung, said                    bool
}

// canopy reads a wisteria recipe's canopy: its length, width and height,
// all three, and how many trunks a side and whether it hangs, if it says.
func (reading reader) canopy(target *canopyAsk) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"length": reading.quantity(&target.length, "m", 0,
				mostCanopyReading),
			"width": reading.quantity(&target.width, "m", 0,
				mostCanopyReading),
			"height": reading.quantity(&target.height, "m", 0,
				mostCanopyReading),
			"trunks": reading.whole(&target.trunks, 1, mostCanopyReading),
			"hung":   reading.boolean(&target.hung),
		}, nil)
		if err != nil {
			return err
		}
		target.said = true
		return reading.all(value, "a canopy", "length", "width", "height")
	}
}

// wisteria is the canopy as the manufactory takes it.
func (ask canopyAsk) wisteria() manufacture.WisteriaCanopy {
	return manufacture.WisteriaCanopy{Length: ask.length, Width: ask.width,
		Height: ask.height, Trunks: int(ask.trunks), Hung: ask.hung}
}
