package named

import (
	"io"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
)

// mosasaurRigScene declares the mosasaur anatomy, binding and coat review scene.
func mosasaurRigScene() Scene {
	return Scene{
		name: "mosasaur-rig", about: "Mosasaur bones, binding and individual coats under matched review light",
		unit: "m", renderers: []Renderer{CPU},
		parameters: []Parameter{
			oneOf("view", "skin", []string{"skin", "bones", "jaw", "head", "head-front", "shoulder", "paddle", "overhead"}, "Whole skin, skeleton, head, shoulder, paddle, or overhead"),
			whole("paint-seed", 41, between(0, 2147483647), "Individual coat, or zero for the reference"),
			number("gape", .40, between(0, .90), "Jaw opening in radians"),
			toggle("voxel-sculpt", true, "Use the joined voxel-sculpted exterior"),
			toggle("skin-finish", true, "Render the filtered scales and wet skin"),
			text("rap-cues", "", "Timed JSON facial keyframes for a rap studio review"),
			toggle("calypso", false, "Use the sung Extinct Calypso performance"),
			oneOf("stroke", "tail", []string{"tail", "pectoral"}, "Tail-led swim or pectoral-led stroke"),
			number("steer", 0, between(-1, 1), "Signed pectoral-run steering command"),
		},
		defaults: Defaults{width: 720, height: 432, rays: 1, wide: 44 * maths.Degree,
			tone: colour.Tone{Exposure: 1.3, Knee: .72, Top: 4}},
		build: buildMosasaurRig,
	}
}

// buildMosasaurRig stages the mosasaur rig studio view with neutral lighting and posed camera.
func buildMosasaurRig(held values, _ io.Writer) (*Built, error) {
	track, err := readMosasaurRapTrack(held.text("rap-cues"))
	if err != nil {
		return nil, err
	}
	world := thing.NewWorld()
	world.Sky = sky.Gradient{Horizon: maths.Grey(.14), Zenith: maths.Grey(.22), Ground: maths.Grey(.055)}
	main, err := emit.NewDistant(maths.V(.43, .75, -.50), maths.RGB(2.65, 2.58, 2.47))
	if err != nil {
		return nil, err
	}
	world.Lamp(main)
	world.Lamp(film.Flood{Up: maths.V(0, .45, -.80), Strength: maths.RGB(.29, .33, .38)})
	options := manufacture.MosasaurSkinOptions{
		Skeleton: true, VoxelSculpt: held.toggle("voxel-sculpt"),
		PaintSeed: uint64(held.whole("paint-seed")), SkinFinish: held.toggle("skin-finish"),
	}
	eyePoint, target := maths.V(1.8, 4.2, -16.4), maths.V(-.78, -.25, 0)
	wide := 44 * maths.Degree
	switch held.choice("view") {
	case "bones":
		options.Part = manufacture.MosasaurSkinBones
		eyePoint = maths.V(2, 9.5, -14.7)
	case "jaw":
		eyePoint, target, wide = maths.V(5.78, .19, -2.68), maths.V(4.32, -.12, 0), 34*maths.Degree
	case "shoulder":
		eyePoint, target, wide = maths.V(2.15, .58, -1.6), maths.V(1.42, -.17, -.3), 38*maths.Degree
	case "paddle":
		eyePoint, target, wide = maths.V(2.84, .82, -3.22), maths.V(1.03, -.43, -.86), 46*maths.Degree
	case "overhead":
		eyePoint, target, wide = maths.V(1.4, 13.8, -7.2), maths.V(-.55, -.2, 0), 48*maths.Degree
	case "head":
		eyePoint, target, wide = maths.V(5.95, .15, -2.85), maths.V(4.47, -.13, 0), 31*maths.Degree
	case "head-front":
		eyePoint, target, wide = maths.V(7.04, .18, -1.12), maths.V(4.48, -.33, 0), 39*maths.Degree
	}
	eye := maths.NewSubspace(eyePoint, maths.LookAt(eyePoint, target), 1)
	advance := func(at time.Duration) (maths.Subspace, error) {
		pose := reefMosasaurPose(at, manufacture.MosasaurStroke(held.choice("stroke")), held.number("steer"))
		pose.Gape = held.number("gape")
		if held.toggle("calypso") {
			pose = mosasaurCalypso(pose, at.Seconds())
		}
		if len(track) > 0 {
			pose = poseMosasaurRap(pose, track, at.Seconds())
		}
		model, err := manufacture.MosasaurSkin(pose, options, maths.Local())
		if err != nil {
			return eye, err
		}
		world.Things = world.Things[:0]
		for _, part := range model {
			world.Add(part)
		}
		return eye, nil
	}
	_, err = advance(0)
	return &Built{world: world, eye: eye, advance: advance, wide: func(time.Duration) float64 { return wide }}, err
}
