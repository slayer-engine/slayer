package named

import (
	"fmt"
	"io"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/fishes"
	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/scene/hanauma"
)

// mosasaurReefScene declares the Hānauma reef swimming and performance scene.
func mosasaurReefScene() Scene {
	return Scene{
		name: "mosasaur-reef", about: "A mosasaur swims past a surveyed reef and a shoal",
		unit: "m", renderers: []Renderer{CPU},
		parameters: []Parameter{
			oneOf("camera", "pass", []string{"pass", "jaw", "sunward", "sunward-jaw", "underside", "wide", "calypso", "rap"}, "Tracking, jaw, underside, reef wide or performance camera"),
			oneOf("light", "earth", []string{"earth", "study"}, "Simulated Hānauma daylight or the earlier study lights"),
			oneOf("surface", "waves", []string{"waves", "fine-waves", "flat"}, "Sampled wind waves, closer-spaced reef waves, or the mean plane"),
			whole("paint-seed", 41, between(0, 2147483647), "Individual coat, or zero for the reference"),
			toggle("fish-voxel-sculpt", false, "Contour and paint the fish skins as voxel meshes"),
			toggle("voxel-sculpt", true, "Use the joined voxel-sculpted exterior"),
			toggle("shelf", false, "Stage the animated reef shelf and two schools"),
			toggle("reef-shoulder", false, "Plant a foreground shoulder and layer an outcrop around open sand"),
			toggle("reef-vent", false, "Release subtle opaque bubble highlights from the basalt outcrop"),
			toggle("rap-pursuit", false, "Use the continuous chase, tall kelp and swimming mollusc performers"),
			oneOf("rap-review", "off", []string{"off", "chase", "chorus"}, "Stage the chase or mollusc review set"),
			toggle("salt-performance", false, "Use the Salt chorus tracking and reef cameras"),
			oneOf("salt-coverage", "cut", []string{"cut", "surface", "underwater", "bioluminescent"}, "Choose the edited Salt cut or a continuous camera"),
			text("salt-crashes", "", "Timed JSON cymbal attacks for the Salt caudal stroke"),
			text("salt-mollusc-words", "", "Salt scene-second word timings for cone-a and cone-b"),
			oneOf("salt-mollusc-witness", "off", []string{"off", "cone-a", "cone-b"}, "Follow a Salt straight-shell singer through a performance review"),
			toggle("caustics", false, "Project wave-focused sunlight into the reef"),
			toggle("reduced-scattering-samples", false, "Sample the Earth water scattering with four path cells and two sky directions"),
			toggle("particle-phase", false, "Use the forward scattering of marine particles in Earth daylight"),
			toggle("wave-sun", false, "Use a local wave normal for the direct Earth Sun"),
			number("wave-offset", 0, between(0, 3600), "Advance only the wind-wave clock by these seconds"),
			toggle("skin-finish", true, "Render the filtered scales and wet skin"),
			text("rap-cues", "", "Timed JSON facial keyframes for the rap performance camera"),
			text("rap-lyrics", "", "Timed JSON in-water lyrics for the rap performance camera"),
			toggle("calypso", false, "Use the sung Extinct Calypso performance"),
			oneOf("stroke", "pectoral", []string{"tail", "pectoral"}, "Pectoral-led stroke or tail-led reference"),
			number("steer", .62, between(-1, 1), "Rear-paddle steering turn"),
		},
		defaults: Defaults{width: 640, height: 360, rays: 2, wide: 60 * maths.Degree,
			tone: colour.Tone{Exposure: 1.65, Knee: .72, Top: 4}},
		build: buildMosasaurReef,
	}
}

// buildMosasaurReef builds the Hānauma reef scene, water boundary, schools and cameras.
func buildMosasaurReef(held values, _ io.Writer) (*Built, error) {
	bed, err := hanauma.SurveyedBed()
	if err != nil {
		return nil, err
	}
	earth := held.choice("light") == "earth"
	if held.toggle("caustics") && !earth {
		return nil, fmt.Errorf("mosasaur reef: caustics need Earth daylight")
	}
	if held.toggle("particle-phase") && !earth {
		return nil, fmt.Errorf("particle-phase requires light: earth")
	}
	if held.toggle("wave-sun") && !earth {
		return nil, fmt.Errorf("wave-sun requires light: earth")
	}
	if earth {
		material := *bed.Material
		material.Shine = nil
		bed.Material = &material
	}
	world := thing.NewWorld()
	vent := held.toggle("reef-vent")
	pursuit := held.toggle("rap-pursuit")
	review := held.choice("rap-review")
	if held.toggle("salt-performance") && (!pursuit || review != "off") {
		return nil, fmt.Errorf("salt-performance needs rap-pursuit with rap-review off")
	}
	coverage := held.choice("salt-coverage")
	if coverage != "cut" && !held.toggle("salt-performance") {
		return nil, fmt.Errorf("salt-coverage requires salt-performance")
	}
	if coverage == "bioluminescent" && !earth {
		return nil, fmt.Errorf("salt bioluminescence requires light: earth")
	}
	if pursuit && held.choice("camera") != "rap" {
		return nil, fmt.Errorf("rap-pursuit requires the rap camera")
	}
	if review != "off" && !pursuit {
		return nil, fmt.Errorf("rap-review requires rap-pursuit")
	}
	shoulder := vent || held.toggle("reef-shoulder")
	shelf := shoulder || pursuit || held.toggle("shelf") || held.choice("camera") == "wide"
	growth, err := stageReefBed(world, bed, shelf)
	if err != nil {
		return nil, err
	}
	if shoulder {
		start := len(world.Things)
		growth, err = stageReefShoulder(world, bed, growth)
		if err != nil {
			return nil, err
		}
		if vent {
			growth, err = stageReefVent(world.Things[start:], growth)
			if err != nil {
				return nil, err
			}
		}
	}
	if pursuit {
		var tall shelfMover
		if review == "off" {
			tall, err = stageMosasaurRapPursuitKelp(bed)
		} else {
			tall, err = stageRapReviewSet(world, bed, review)
		}
		if err != nil {
			return nil, err
		}
		var forest shelfMover
		if held.toggle("salt-performance") {
			forest, err = stageSaltReefFloor(world, bed)
			if err != nil {
				return nil, err
			}
		}
		base := growth
		growth = func(clock time.Duration) ([]thing.Thing, error) {
			plants, err := base(clock)
			if err != nil {
				return nil, err
			}
			columns, err := tall(clock)
			if err != nil || forest == nil {
				return append(plants, columns...), err
			}
			fronds, err := forest(clock)
			return append(append(plants, columns...), fronds...), err
		}
		if coverage == "bioluminescent" {
			glow, err := saltReefBioluminescence(bed)
			if err != nil {
				return nil, err
			}
			ground := growth
			growth = func(clock time.Duration) ([]thing.Thing, error) {
				plants, err := ground(clock)
				if err != nil {
					return nil, err
				}
				luminous, err := glow(clock)
				return append(plants, luminous...), err
			}
		}
	}
	surfaceMode := held.choice("surface")
	water := reefWaveState{flat: surfaceMode == "flat", fine: surfaceMode == "fine-waves", earth: earth, offset: held.number("wave-offset")}
	surface, err := water.surface(0)
	if err != nil {
		return nil, err
	}
	look, err := reefWater(world, earth, held.toggle("particle-phase"), held.toggle("reduced-scattering-samples"))
	if err != nil {
		return nil, err
	}
	if coverage == "bioluminescent" {
		if err := dimSaltReefDaylight(world); err != nil {
			return nil, err
		}
	}
	if held.toggle("salt-performance") && earth && !water.flat {
		sea, samples := water.grid()
		slopes, err := arid.GlintSlopes(sea, water.extent(), samples)
		if err != nil {
			return nil, err
		}
		look.SlopeVariance = slopes.Unresolved
	}
	waterOrigin := maths.V(194, 0, 252)
	boundary := world.Add(thing.Thing{Shape: surface,
		Motion:   thing.Still(maths.NewSubspace(waterOrigin, maths.Identity, 1)),
		Material: look,
	})
	world.OceanSurface = &thing.OceanSurface{
		Boundary: boundary, Mean: waterOrigin, ExtentMetres: water.extent(), MetresPerUnit: 1,
		InfiniteMeanPlane: true, SunLampIndex: -1, FillLampIndex: -1,
	}
	ocean := world.OceanSurface
	if earth {
		ocean.DirectSunMeanPlane = true
		ocean.SunWaveFocus = held.toggle("caustics")
		ocean.SunWaveNormal = ocean.SunWaveFocus || held.toggle("wave-sun")
		ocean.SunRoute = thing.OceanSunRouteGroundlessAir
		ocean.SunLampIndex = 0
	} else {
		ocean.SpotInscatter = true
	}

	book, err := manufacture.ReadFishProfiles("fish.yaml", fishes.Embedded())
	if err != nil {
		return nil, err
	}
	return stageMosasaurPass(held, world, boundary, book, growth, water)
}

// stageReefBed adds the surveyed seabed, sand finish, stones and kelp movers to world.
func stageReefBed(world *thing.World, bed thing.Thing, shelf bool) (shelfMover, error) {
	if !shelf {
		world.Add(bed)
		plants, err := reefKelp(bed)
		for _, plant := range plants {
			world.Add(plant)
		}
		return nil, err
	}
	finish := *bed.Material
	finish.Texture = shelfSand{underlying: finish.Texture, frame: bed.At(0)}
	bed.Material = &finish
	world.Add(bed)
	stones, err := shelfStones(bed)
	if err != nil {
		return nil, err
	}
	for _, stone := range stones {
		world.Add(stone)
	}
	return shelfKelp(bed)
}

const reefWaterExtent = 256

type reefWaveState struct {
	flat, fine, earth bool
	offset            float64
}

// extent returns the square water patch side length in metres.
func (water reefWaveState) extent() float64 {
	if water.fine {
		return reefWaterExtent / 2
	}
	return reefWaterExtent
}

// surface builds the smoothed infinite-mean ocean boundary shape at clock.
func (water reefWaveState) surface(clock time.Duration) (*arid.InfiniteMeanContinuation, error) {
	field, err := water.field(clock)
	if err != nil {
		return nil, err
	}
	surface, err := arid.NewInfiniteMeanContinuation(field, 0, 20)
	if err != nil {
		return nil, err
	}
	return surface.WithApproximateSmoothNormals()
}

// field samples the wave height field at clock or returns a flat plane when flat is set.
func (water reefWaveState) field(clock time.Duration) (*shape.HeightField, error) {
	if water.flat {
		return shape.NewHeightField(make([]float64, 4), 2, water.extent())
	}
	sea, samples := water.grid()
	return arid.NewHeightField(arid.HeightFieldConfig{
		Sea: sea, Extent: water.extent(), Samples: samples,
		Seed: 112, Seconds: clock.Seconds() + water.offset,
	})
}

// grid returns the sea spectrum parameters and height-field sample count.
func (water reefWaveState) grid() (oceantex.Sea, int) {
	wind := 2.8
	if water.earth {
		wind = 10 * 1852. / 3600 // EPA station wind speed, in metres per second.
	}
	samples := 257
	if water.fine {
		samples = 513
	}
	return oceantex.Sea{Wind: wind, Fetch: 3400, Depth: 11}, samples
}

// reefWater configures the reef sky, lights and seawater medium on world.
func reefWater(world *thing.World, earth, particlePhase, reducedSamples bool) (*thing.Material, error) {
	if earth {
		return hanaumaDaylight(world, particlePhase, reducedSamples)
	}
	world.Sky = sky.Gradient{
		Horizon: maths.RGB(.35, .57, .82),
		Zenith:  maths.RGB(.14, .35, .74),
		Ground:  maths.RGB(.025, .085, .14),
	}
	world.Lamp(film.Spot{At: maths.V(202, -1.45, 246), Aim: maths.V(-.39, -1, .62),
		Cone: 50 * maths.Degree, Soft: 22 * maths.Degree, Strength: maths.RGB(240, 235, 219)})
	world.Lamp(film.Spot{At: maths.V(186, -2.2, 262), Aim: maths.V(.37, -1, -.35),
		Cone: 59 * maths.Degree, Soft: 26 * maths.Degree, Strength: maths.RGB(45, 124, 161)})
	world.Lamp(film.Flood{Up: maths.V(.2, .65, -.49), Strength: maths.RGB(.23, .43, .46)})
	medium, err := thing.NewClearMediumWithScattering("reef seawater",
		maths.RGB(.19, .028, .012), maths.RGB(.012, .014, .015), .24, 1, 8, 34)
	if err != nil {
		return nil, err
	}
	return &thing.Material{Name: "reef seawater", Through: 1, Gloss: 1, Index: 1.333, ClearMedium: medium}, nil
}

// stageMosasaurPass wires the reef movers, mosasaur animation, gaze and camera closure.
func stageMosasaurPass(held values, world *thing.World, boundary *thing.Thing,
	book *manufacture.FishProfiles, growth shelfMover, water reefWaveState,
) (*Built, error) {
	voxelFish := held.toggle("fish-voxel-sculpt")
	pursuit := held.toggle("rap-pursuit")
	review := held.choice("rap-review")
	movers := []shelfMover{growth}
	if review == "off" {
		var err error
		movers, err = reefMovers(book, growth, voxelFish, held.choice("camera") == "rap" && !pursuit)
		if err != nil {
			return nil, err
		}
	}
	yellowtail, err := book.NewCaliforniaYellowtail(manufacture.FishOptions{VoxelSculpt: voxelFish})
	if err != nil {
		return nil, err
	}
	track, err := readMosasaurRapTrack(held.text("rap-cues"))
	if err != nil {
		return nil, err
	}
	salt := held.toggle("salt-performance")
	molluscWitness := held.choice("salt-mollusc-witness")
	words, err := readSaltMolluscWords(held.text("salt-mollusc-words"))
	if err != nil {
		return nil, err
	}
	if words != nil && !salt {
		return nil, fmt.Errorf("salt-mollusc-words requires the Salt pursuit performers")
	}
	if molluscWitness != "off" && !salt {
		return nil, fmt.Errorf("salt-mollusc-witness requires the Salt pursuit performers")
	}
	crashes, err := readSaltCrashes(held.text("salt-crashes"))
	if err != nil {
		return nil, err
	}
	schoolCentre, schoolMember := rapFilmSchool, rapFilmSchoolMember
	sardines := rapFilmSchoolPacket
	if salt {
		schoolCentre, schoolMember = saltSchoolCentre, saltSchoolMember
		sardines = saltSchoolCount
	}
	lyrics, err := readRapLyrics(held.text("rap-lyrics"))
	if err != nil {
		return nil, err
	}
	staticThings := len(world.Things)
	camera := held.choice("camera")
	stroke := manufacture.MosasaurStroke(held.choice("stroke"))
	rapEye := func(seconds float64) (maths.Subspace, float64, float64) {
		return rapLyricEye(seconds, stroke)
	}
	var lyricCuts []float64
	if pursuit {
		rapEye = rapFilmEye
		lyricCuts = rapFilmCutaways[:]
	}
	if review == "chorus" {
		rapEye = rapReviewChorusEye
		lyricCuts = nil
	}
	if review == "chase" {
		rapEye = rapReviewChaseEye
		lyricCuts = nil
	}
	if salt {
		rapEye = saltPerformanceCamera
		lyricCuts = saltPerformanceCuts[:]
	}
	// The cut remains the singer's reference when an editorial camera
	// observes it from elsewhere, so the filmed performance intercuts.
	performanceEye := rapEye
	switch molluscWitness {
	case "cone-a":
		rapEye = saltMolluscWitnessCamera
		lyricCuts = nil
	case "cone-b":
		rapEye = saltSecondMolluscWitnessCamera
		lyricCuts = nil
	}
	switch held.choice("salt-coverage") {
	case "surface":
		rapEye = saltSurfaceCoverageCamera
		lyricCuts = nil
	case "underwater":
		rapEye = saltUnderwaterCoverageCamera
		lyricCuts = nil
	case "bioluminescent":
		rapEye = saltGlowCoverageCamera
		lyricCuts = nil
	}
	if pursuit && review != "chorus" {
		school, err := stageRapFilmSchool(book, voxelFish, sardines, salt, schoolMember)
		if err != nil {
			return nil, err
		}
		movers = append(movers, school)
	}
	if camera == "rap" && review != "chase" {
		var molluscs shelfMover
		var err error
		if pursuit {
			molluscs, err = stageMosasaurRapPursuitMolluscs(book, voxelFish, words)
		} else {
			molluscs, err = stageMosasaurRapMolluscs()
		}
		if err != nil {
			return nil, err
		}
		movers = append(movers, molluscs)
	}
	if len(lyrics) > 0 && camera != "rap" {
		return nil, fmt.Errorf("rap-lyrics requires the rap camera")
	}
	singing := held.toggle("calypso") || camera == "calypso"
	cameraOffset, cameraTarget := maths.V(3.6, -.50, -11.7), maths.V(-.65, -1.12, 0)
	wide := 56 * maths.Degree
	switch camera {
	case "jaw":
		cameraOffset, cameraTarget = maths.V(6.55, .10, -3.1), maths.V(4.34, -.27, 0)
		wide = 39 * maths.Degree
	case "sunward-jaw":
		cameraOffset, cameraTarget = maths.V(6.90, .42, 3.14), maths.V(4.38, -.32, 0)
		wide = 39 * maths.Degree
	case "sunward":
		cameraOffset, cameraTarget = maths.V(2.4, 2.1, 11.9), maths.V(-.5, -.5, 0)
		wide = 58 * maths.Degree
	case "underside":
		cameraOffset, cameraTarget = maths.V(-1.75, -4.75, -2.65), maths.V(-.45, .60, .15)
		wide = 104 * maths.Degree
	case "wide":
		wide = 68 * maths.Degree
	}
	advance := func(at time.Duration) (maths.Subspace, error) {
		t := min(3, max(0, at.Seconds()))
		centre := maths.V(192+1.2*t, -5.2+.13*math.Sin(1.4*t), 257+.3*t)
		heading := maths.About(maths.Up, -.24+.09*math.Sin(1.35*t))
		steer := held.number("steer") * (maths.Smooth(.35, 1.4, t) - maths.Smooth(2.15, 3, t))
		pose := reefMosasaurPose(at, stroke, steer)
		pose.Gape = reefMosasaurGape(t)
		if stroke == manufacture.MosasaurPectoralStroke {
			centre.X += .14 * (math.Sin(pose.Phase-.62) - math.Sin(.45-.62))
			centre.Y += .09 * math.Sin(pose.Phase+.38)
			centre.Z += .31 * held.number("steer") * t * t
			yaw := -.24 - .18*held.number("steer")*t
			heading = maths.Rotation(maths.Up, yaw).
				Then(maths.Rotation(maths.XAxis, -.20*steer+.055*math.Sin(pose.Phase)))
		}
		if singing {
			seconds := min(8, max(0, at.Seconds()))
			centre, heading = calypsoSwim(seconds)
			pose.Steer = calypsoSteering(seconds, held.number("steer"))
			pose = mosasaurCalypso(pose, seconds)
		}
		if camera == "rap" {
			seconds := max(0, at.Seconds())
			quarry := rapQuarryCentre(seconds)
			if pursuit {
				centre, heading, pose = rapFilmPredatorPose(seconds)
				quarry = schoolCentre(seconds)
			} else {
				var steer float64
				pose.Phase = rapStrokePhase(seconds, stroke)
				pose.Amplitude = .4 + .13*rapChaseAmount(seconds)
				centre, heading, steer = mosasaurRapSwim(seconds, pose.Phase)
				pose.Steer = steer * held.number("steer")
			}
			pose = poseMosasaurRap(pose, track, seconds)
			eye, field, _ := performanceEye(seconds)
			if salt {
				pose = poseSaltPerformance(pose, crashes, seconds)
				pose = saltPerformanceGaze(pose, centre, heading, eye, quarry, seconds)
			} else {
				pose = poseRapGazeToward(pose, centre, heading, eye, field, seconds, quarry)
			}
		}
		var animal, lead []thing.Thing
		if review != "chorus" {
			var err error
			options := manufacture.MosasaurSkinOptions{
				Skeleton: true, VoxelSculpt: held.toggle("voxel-sculpt"),
				PaintSeed: uint64(held.whole("paint-seed")), SkinFinish: held.toggle("skin-finish"),
			}
			if salt {
				options.BattleSkin = true
				options.HeadScale = saltHeadScale
				options.EyeScale = saltEyeScale
				options.GularAttachment = true
				options.ExposedDentition = true
			}
			animal, err = manufacture.MosasaurSkin(pose, options,
				maths.NewSubspace(centre, heading, 1))
			if err != nil {
				return maths.Subspace{}, err
			}
			if salt && water.earth {
				stageMosasaurFaceBounce(animal)
			}
			// The school drifts across the foreground, then veers away from the head.
			fishPos, fishFacing := reefPilotSchoolRoute(t)
			pilot, err := manufacture.MakeAtTime(yellowtail, manufacture.Sow(213), "quick", at)
			if err != nil {
				return maths.Subspace{}, err
			}
			leader := maths.NewSubspace(fishPos.Add(maths.V(1.42, .39, .72)), fishFacing, .78)
			if camera == "rap" {
				seconds := at.Seconds()
				leader = rapQuarryPlacement(seconds, .78)
				if pursuit {
					fish := schoolCentre(seconds)
					travel := schoolCentre(seconds + .025).Sub(schoolCentre(seconds - .025))
					leader = maths.NewSubspace(fish, reefFishFacing(travel, .10*math.Sin(seconds*2.3)), .78)
				}
				leader.Origin = leader.Origin.Add(maths.V(.64, .20, 1.05))
			}
			lead, err = pilot.Things(leader)
			if err != nil {
				return maths.Subspace{}, err
			}
		}
		world.Things = world.Things[:staticThings]
		for _, one := range animal {
			world.Add(one)
		}
		if err := advanceReefShelves(world, boundary, water, movers, growth != nil, at); err != nil {
			return maths.Subspace{}, err
		}
		for _, one := range lead {
			world.Add(one)
		}
		if camera == "wide" {
			from, target := maths.V(202, -2.2, 246), maths.V(195, -5.65, 257.8)
			return maths.NewSubspace(from, maths.LookAt(from, target), 1), nil
		}
		offset := cameraOffset.Sub(maths.V(.18*t, 0, 0))
		aim := cameraTarget
		if camera == "calypso" {
			offset, aim, _ = calypsoCamera(at.Seconds())
		}
		if camera == "rap" {
			for _, glyph := range lyrics.thingsInShot(at.Seconds(), rapEye, lyricCuts) {
				world.Add(glyph)
			}
			eye, _, _ := rapEye(at.Seconds())
			return eye, nil
		}
		from := centre.Add(heading.Out(offset))
		target := centre.Add(heading.Out(aim))
		return maths.NewSubspace(from, maths.LookAt(from, target), 1), nil
	}
	eye, err := advance(0)
	lens := func(at time.Duration) float64 {
		if camera == "calypso" {
			_, _, field := calypsoCamera(at.Seconds())
			return field
		}
		if camera == "rap" {
			_, field, _ := rapEye(at.Seconds())
			return field
		}
		return wide
	}
	var media []*thing.Material
	if !salt {
		media = []*thing.Material{boundary.Material}
	}
	return &Built{world: world, eye: eye, advance: advance,
		wide: lens, media: media, oceanCamera: salt}, err
}

// reefMovers returns the animated kelp and fish school movers for the reef pass.
func reefMovers(book *manufacture.FishProfiles, growth shelfMover, voxelFish, chase bool) ([]shelfMover, error) {
	if growth != nil {
		return moveMosasaurShelf(book, growth, voxelFish, chase)
	}
	school, err := book.NewMediterraneanChromis(manufacture.FishOptions{School: 60, SchoolMotion: true, VoxelSculpt: voxelFish})
	if err != nil {
		return nil, err
	}
	from := manufacture.Sow(410)
	return []shelfMover{func(clock time.Duration) ([]thing.Thing, error) {
		shoal, err := manufacture.MakeAtTime(school, from, "quick", clock)
		if err != nil {
			return nil, err
		}
		at := min(3, max(0, clock.Seconds()))
		position, facing := reefPilotSchoolRoute(at)
		return shoal.Things(maths.NewSubspace(position, facing, 1))
	}}, nil
}

// reefPilotSchoolRoute returns the position and orientation of the pilot chromis school at seconds.
func reefPilotSchoolRoute(seconds float64) (maths.Vec, maths.Orientation) {
	position := maths.V(194.75+.68*seconds+.25*seconds*seconds,
		-6.42+.12*math.Sin(1.8*seconds), 250.45+.38*seconds)
	tangent := maths.V(.68+.50*seconds, .216*math.Cos(1.8*seconds), .38)
	bank := -.135 * maths.Smooth(.5, 2.1, seconds)
	return position, reefFishFacing(tangent, bank)
}

// Fish geometry faces +X. Aim that axis along the route before
// banking, so the school climbs and turns as it travels.
func reefFishFacing(tangent maths.Vec, bank float64) maths.Orientation {
	yaw := maths.About(maths.Up, math.Atan2(-tangent.Z, tangent.X))
	pitch := maths.About(maths.ZAxis, math.Atan2(tangent.Y, math.Hypot(tangent.X, tangent.Z)))
	return yaw.Then(pitch).Then(maths.About(maths.XAxis, bank))
}

// advanceReefShelves updates the wave boundary and advances all movers for clock.
func advanceReefShelves(world *thing.World, boundary *thing.Thing, water reefWaveState,
	movers []shelfMover, shelf bool, clock time.Duration,
) error {
	if shelf && !water.flat {
		surface, err := water.surface(max(0, clock))
		if err != nil {
			return err
		}
		boundary.Shape = surface
	}
	for _, move := range movers {
		parts, err := move(clock)
		if err != nil {
			return err
		}
		for _, part := range parts {
			world.Add(part)
		}
	}
	return nil
}

// reefMosasaurGape times the mouth opening through the turn. The jaw
// opens slowly, holds through the bank, then returns to its closed pose.
func reefMosasaurGape(seconds float64) float64 {
	open := maths.Smooth(.28, 1.10, seconds)
	close := maths.Smooth(1.44, 2.06, seconds)
	return .63 * (open - close)
}

// reefMosasaurPose returns the base swim pose at clock at for stroke and steer.
func reefMosasaurPose(at time.Duration, stroke manufacture.MosasaurStroke, steer float64) manufacture.MosasaurSkinPose {
	period := 2.
	if stroke == manufacture.MosasaurPectoralStroke {
		period = 1.65
	}
	return manufacture.MosasaurSkinPose{
		Phase: 2*math.Pi*at.Seconds()/period + .45, Amplitude: .4, Stroke: stroke, Steer: steer,
	}
}

// reefKelp stages the sparse static kelp plants along the pilot swim corridor.
func reefKelp(bed thing.Thing) ([]thing.Thing, error) {
	file, raw, err := manufacture.EmbeddedAlgaBook("kelp")
	if err != nil {
		return nil, err
	}
	book, err := manufacture.ReadKelpProfiles(file, raw)
	if err != nil {
		return nil, err
	}
	kelp, err := book.NewGiantKelp("moderate", false)
	if err != nil {
		return nil, err
	}
	// Sparse, separate patches on either side of the swim corridor. Heights
	// come from the same triangulated relief the camera sees.
	spots := []struct{ x, z, scale float64 }{
		{190, 246, .45}, {189, 247, .35}, {188, 248, .39}, {188, 250, .30},
		{185, 252, .46}, {184, 254, .33}, {186, 256, .37},
		{208, 249, .52}, {209, 251, .40}, {211, 252, .29}, {211, 255, .38},
		{208, 260, .48}, {205, 263, .47}, {208, 264, .36},
		{197, 267, .38}, {194, 266, .43}, {192, 268, .42}, {189, 267, .49},
	}
	ground := bed.At(0)
	hitter, ok := bed.Shape.(shape.Hitter)
	if !ok {
		return nil, fmt.Errorf("reef bed does not support exact ray intersections")
	}

	var plants []thing.Thing
	for i, spot := range spots {
		ray := maths.NewRay(maths.V(spot.x, 0, spot.z), maths.Up.Scale(-1))
		depth, hit := hitter.Hit(ground.RayIn(ray), 0, 50)
		if !hit {
			return nil, fmt.Errorf("reef kelp root outside submerged survey at %.1f, %.1f", spot.x, spot.z)
		}
		plant, err := manufacture.Make(kelp, manufacture.Sow(130+uint64(i)))
		if err != nil {
			return nil, err
		}
		root := ray.Point(depth).Sub(maths.V(0, .04, 0))
		parts, err := plant.Things(maths.NewSubspace(root, maths.About(maths.Up, float64(i)*2.4), spot.scale))
		if err != nil {
			return nil, err
		}
		plants = append(plants, parts...)
	}
	return plants, nil
}
