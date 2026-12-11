package named

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// saltReefBioluminescence returns a mover for the fourth Salt view.
// Emitters stay in reef or water coordinates across every camera cut.
func saltReefBioluminescence(bed thing.Thing) (shelfMover, error) {
	const seed = 12431
	colony := &thing.Material{Name: "reef colony, blue-green luminous tips",
		Colour: maths.RGB(.012, .048, .042), Glow: maths.RGB(.014, .39, .28), Limb: .55}
	kernel := shape.Sphere{Radius: 1}
	bead := func(p maths.Vec, radius float64, coat *thing.Material) thing.Thing {
		return thing.Thing{Shape: kernel, Material: coat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, radius))}
	}
	// A few compact rosettes follow the surveyed shelf. Their tips form
	// a scalloped cap rising less than ten centimetres above the bed.
	var colonies []thing.Thing
	for index, t := range [...]float64{0, 2.4, 4.8, 7.2, 9.6, 10.8} {
		p, facing, _ := rapFilmPredatorPose(t)
		side := float64(2*(index%2) - 1)
		p = p.Add(facing.Out(maths.V(0, 0, side*(2.4+noise.Hash(seed, int64(index))))))
		for bud := range 6 {
			i := int64(index*6 + bud)
			angle := t + 2*math.Pi*float64(bud)/5
			reach := .067
			r := .032 + .010*noise.Hash(seed+1, i)
			if bud == 5 {
				reach, r = 0, .057
			}
			site := shelfSite{x: p.X + reach*math.Cos(angle), z: p.Z + reach*math.Sin(angle)}
			root, err := shelfRoot(bed, site)
			if err != nil {
				return nil, err
			}
			colonies = append(colonies, bead(root.Add(maths.Up.Scale(.43*r)), r, colony))
		}
	}

	// Each sample is a patch of suspended plankton. The tail stirs the
	// patch at its scene time, after which it drifts gently with the water.
	type patch struct {
		at, radius, phase float64
		point             maths.Vec
	}
	patches := make([]patch, 0, 72)
	for i := range cap(patches) {
		k := int64(i)
		at := 12 * (float64(i) + noise.Hash(seed+2, k)) / float64(cap(patches))
		p, facing, _ := rapFilmPredatorPose(at)
		z := (.55 + .9*noise.Hash(seed+3, k)) * float64(2*(i%2)-1)
		point := p.Add(facing.Out(maths.V(-5.6+.7*noise.Hash(seed+4, k), noise.Hash(seed+5, k)-.5, z)))
		patches = append(patches, patch{at: at, radius: .032 + .034*noise.Hash(seed+6, k),
			phase: 2 * math.Pi * noise.Hash(seed+7, k), point: point})
	}
	return func(clock time.Duration) ([]thing.Thing, error) {
		t := clock.Seconds()
		out := make([]thing.Thing, 0, len(colonies)+len(patches))
		out = append(out, colonies...)
		for _, patch := range patches {
			age := t - patch.at
			p := patch.point.Add(maths.V(.045*age, .07*math.Sin(.77*age+patch.phase), .035*age))
			pulse := maths.Smooth(-.10, .14, age) * (1 - maths.Smooth(.24, 1.65, age))
			light := .16 + .10*(1+math.Sin(.72*t+patch.phase)) + 1.05*pulse
			coat := &thing.Material{Name: "disturbed luminous plankton",
				Colour: maths.RGB(.005, .013, .016), Glow: maths.RGB(.013, .41, .49).Scale(light), Limb: .68}
			out = append(out, bead(p, patch.radius, coat))
		}
		return out, nil
	}, nil
}
