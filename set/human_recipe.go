package set

import (
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	yaml "gopkg.in/yaml.v3"
)

// humanRecipe uses the same constructor for planning, display and renders.
func (reading reader) humanRecipe(name, block *yaml.Node) error {
	var base string
	var clip manufacture.BioformClipSpec
	if err := reading.keys(block, map[string]step{
		"kind":      reading.word(&base, manufacture.KindNames()...),
		"human":     func(_, _ *yaml.Node) error { return nil },
		"pose-clip": reading.poseClip(&clip),
	}, nil); err != nil {
		return err
	}
	if err := reading.all(block, "a human recipe", "kind", "human"); err != nil {
		return err
	}
	row, err := manufacture.KindNamed(base)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	spec, err := manufacture.HumanReference(row)
	if err != nil {
		return reading.refuse(valueNode(block, "kind"), "%v", err)
	}
	controls := valueNode(block, "human")
	spec, err = reading.humanControls(controls, spec)
	if err != nil {
		return err
	}
	row, err = manufacture.WithHumanSpec(row, spec)
	if err != nil {
		return reading.refuse(controls, "%v", err)
	}
	hasClip := says(block, "pose-clip")
	if hasClip {
		row, err = manufacture.WithBioformClip(row, clip)
		if err != nil {
			return reading.refuse(valueNode(block, "pose-clip"), "%v", err)
		}
	}
	reading.set.recipes[name.Value] = Recipe{kind: base, profileKind: &row, poseClip: hasClip, human: true}
	return nil
}

// humanControls applies bounded authored anatomy overrides to the selected human profile.
func (reading reader) humanControls(block *yaml.Node, spec primates.HumanSpec) (primates.HumanSpec, error) {
	var chest primates.HumanChestControls
	ears := spec.AuricleControls()
	tone := primates.SkinTone{Melanin: spec.Torso.Melanin, Vascular: spec.Torso.Vascular,
		Undertone: spec.Torso.Undertone}
	if err := reading.keys(block, map[string]step{
		"stature":    reading.number(&spec.Stature, 1.45, 2.05),
		"leg-length": reading.number(&spec.LegLength, 0.9, 1.1),
		"torso": reading.block(map[string]step{
			"width":      reading.number(&spec.Torso.Width, 0.8, 1.22),
			"depth":      reading.number(&spec.Torso.Depth, 0.78, 1.3),
			"age-years":  reading.number(&spec.Torso.AgeYears, 20, 80),
			"compliance": reading.number(&spec.Torso.Compliance, 0, 1),
			"gravity":    reading.number(&spec.Torso.Gravity, 0, 1),
		}),
		"proportions": reading.block(map[string]step{
			"shoulder-breadth":   reading.number(&spec.Proportions.ShoulderBreadth, 0.91, 1.1),
			"hip-breadth":        reading.number(&spec.Proportions.HipBreadth, 0.94, 1.12),
			"cranial-breadth":    reading.number(&spec.Proportions.CranialBreadth, 0.93, 1.1),
			"arm-drop":           reading.number(&spec.Proportions.ArmDrop, 0.88, 1.12),
			"arm-girth":          reading.number(&spec.Proportions.ArmGirth, 0.88, 1.16),
			"leg-girth":          reading.number(&spec.Proportions.LegGirth, 0.9, 1.13),
			"nasal-breadth":      reading.number(&spec.Proportions.NasalBreadth, 0.88, 1.15),
			"nasal-projection":   reading.number(&spec.Proportions.NasalProjection, 0.83, 1.16),
			"mandibular-breadth": reading.number(&spec.Proportions.MandibularBreadth, 0.9, 1.12),
		}),
		"skin": reading.block(map[string]step{
			"melanin":  reading.number(&tone.Melanin, 0, 1),
			"vascular": reading.number(&tone.Vascular, 0, 1),
			"red":      reading.number(&tone.Undertone.Red, -1, 1),
			"gold":     reading.number(&tone.Undertone.Gold, -1, 1),
			"olive":    reading.number(&tone.Undertone.Olive, -1, 1),
		}),
		"ears": reading.block(map[string]step{
			"height":     reading.number(&ears.Height, 0.058, 0.071),
			"width":      reading.number(&ears.Width, 0.03, 0.039),
			"projection": reading.number(&ears.Projection, 0.013, 0.024),
			"back-tilt":  reading.number(&ears.BackTilt, 0.14, 0.32),
			"asymmetry":  reading.number(&ears.Asymmetry, -0.035, 0.035),
		}),
		"pelvis": reading.block(map[string]step{
			"outer-fullness": reading.number(&spec.Vulvar.OuterFullness, 0.72, 1.32),
			"inner-fullness": reading.number(&spec.Vulvar.InnerFullness, 0.65, 1.5),
			"asymmetry":      reading.number(&spec.Vulvar.Asymmetry, -0.25, 0.25),
		}),
		"chest": reading.block(map[string]step{
			"common": reading.humanChestSide(&chest.Common),
			"left":   reading.humanChestSide(&chest.Left),
			"right":  reading.humanChestSide(&chest.Right),
		}),
	}, nil); err != nil {
		return spec, err
	}
	if says(block, "pelvis") && spec.Anatomy != primates.FemaleAnatomy {
		return spec, reading.refuse(valueNode(block, "pelvis"), "pelvic form controls require the female reference")
	}
	if says(block, "ears") {
		spec = spec.WithAuricles(ears)
	}
	spec = spec.WithSkinTone(tone)
	spec, err := spec.WithChestControls(chest)
	if err != nil {
		return spec, reading.refuse(block, "%v", err)
	}
	return spec, nil
}

// humanChestSide reads the optional geometric controls for one side of the chest.
func (reading reader) humanChestSide(side *primates.ChestSideControls) step {
	return reading.block(map[string]step{
		"width":                reading.optionalHumanFloat(&side.Width, 0.055, 0.11),
		"projection":           reading.optionalHumanFloat(&side.Projection, 0, 0.103),
		"height":               reading.optionalHumanFloat(&side.Height, -0.02, 0.02),
		"areola-radius":        reading.optionalHumanFloat(&side.AreolaRadius, 0.01, 0.03),
		"papilla-radius":       reading.optionalHumanFloat(&side.PapillaRadius, 0.002, 0.008),
		"papilla-projection":   reading.optionalHumanFloat(&side.PapillaProjection, 0.001, 0.009),
		"root-outward":         reading.optionalHumanFloat(&side.RootOutward, -0.024, 0.024),
		"upper-fullness":       reading.optionalHumanFloat(&side.UpperFullness, -1, 1),
		"lower-fullness":       reading.optionalHumanFloat(&side.LowerFullness, -1, 1),
		"lower-pole-length":    reading.optionalHumanFloat(&side.LowerPoleLength, -1, 1),
		"areola-outward":       reading.optionalHumanFloat(&side.AreolaOutward, -0.015, 0.015),
		"areola-up":            reading.optionalHumanFloat(&side.AreolaUp, -0.035, 0.035),
		"papilla-outward-tilt": reading.optionalHumanFloat(&side.PapillaOutwardTilt, -0.44, 0.44),
		"papilla-up-tilt":      reading.optionalHumanFloat(&side.PapillaUpTilt, -0.44, 0.44),
		"without-areola": func(key, value *yaml.Node) error {
			var disabled bool
			if err := reading.boolean(&disabled)(key, value); err != nil {
				return err
			}
			side.WithoutAreola = &disabled
			return nil
		},
	})
}

// optionalHumanFloat preserves an explicitly supplied number after checking its range.
func (reading reader) optionalHumanFloat(target **float64, lo, hi float64) step {
	return func(key, value *yaml.Node) error {
		var amount float64
		if err := reading.number(&amount, lo, hi)(key, value); err != nil {
			return err
		}
		*target = &amount
		return nil
	}
}
