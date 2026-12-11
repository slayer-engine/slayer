package session

import "github.com/slayer-engine/scrith/scene/thing"

// exposedGlows is things whose materials give their glow in the kit's
// light, a flame's, with each such material copied once and its glow put
// at the picture's exposure, as the flame's lamp is; every other thing is
// as it was. The things' own materials are shared and never changed.
func exposedGlows(things []thing.Thing, exposure float64) []thing.Thing {
	copies := map[*thing.Material]*thing.Material{}
	var made []thing.Thing
	for index, each := range things {
		material := each.Material
		if material == nil || !material.Exposed {
			continue
		}
		if made == nil {
			made = append([]thing.Thing(nil), things...)
		}
		if copies[material] == nil {
			lit := *material
			lit.Glow, lit.Exposed = material.Glow.Scale(exposure), false
			copies[material] = &lit
		}
		made[index].Material = copies[material]
	}
	if made == nil {
		return things
	}
	return made
}
