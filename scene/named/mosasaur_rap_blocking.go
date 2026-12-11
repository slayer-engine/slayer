package named

import (
	"io"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/scene/hanauma"
)

// mosasaurBlockingScene declares the skeletal pursuit blocking preview scene.
func mosasaurBlockingScene() Scene {
	return Scene{
		name: "mosasaur-rap-blocking", about: "Skeletal pursuit through proxy kelp over the surveyed shelf",
		unit: "m", renderers: []Renderer{CPU},
		parameters: []Parameter{
			oneOf("view", "wide", []string{"wide", "kelp", "plan", "pursuit"}, "Shelf crossing, kelp fly-through, overhead, or fast pursuit"),
		},
		defaults: Defaults{width: 640, height: 360, rays: 1, wide: 70 * maths.Degree,
			tone: colour.Tone{Exposure: 1, Knee: .8, Top: 4}},
		build: buildMosasaurBlocking,
	}
}

// The animal cruises continuously. Pursuit pulses add distance to the
// lap, so swimming speed never resets when a musical accent ends.
func rapPursuitStation(seconds float64) float64 {
	return -.47 + .128*seconds + .13*maths.Smooth(1.4, 5.6, seconds) +
		.15*maths.Smooth(14.9, 19.4, seconds) + .12*maths.Smooth(22.9, 27.2, seconds) +
		.15*maths.Smooth(34.4, 39.7, seconds)
}

// rapPursuitPath returns the world-space pursuit oval coordinate at station.
func rapPursuitPath(station float64) maths.Vec {
	return maths.V(198+15*math.Sin(station), -5.65-.72*math.Sin(2*station+.4),
		264-7.2*math.Cos(station))
}

// rapPursuitPredator returns the predator centre on the blocking pursuit path at seconds.
func rapPursuitPredator(seconds float64) maths.Vec {
	return rapPursuitPath(rapPursuitStation(seconds))
}

// rapPursuitSchool returns the quarry school centre on the blocking pursuit path at seconds.
func rapPursuitSchool(seconds float64) maths.Vec {
	// The shoal has its own clock and sprints as the predator closes.
	station := .31 + .123*seconds - .14*maths.Smooth(0, 4.0, seconds) +
		.27*maths.Smooth(4.02, 6.3, seconds) + .10*maths.Smooth(8.5, 11.6, seconds) +
		.11*maths.Smooth(17.85, 20.1, seconds) +
		.12*maths.Smooth(26.2, 28.9, seconds) +
		.15*maths.Smooth(26.5, 33.5, seconds) + .13*maths.Smooth(37.0, 39.7, seconds)
	dart := rapPulse(seconds, 4.05, 5.02, 7.2) + rapPulse(seconds, 17.85, 18.75, 21.1) +
		rapPulse(seconds, 37, 37.95, 40.6)
	// The shoal banks away from the approach and climbs, then reforms.
	side := maths.V(7.2*math.Sin(station), 0, -15*math.Cos(station)).Unit()
	return rapPursuitPath(station).Add(side.Scale(.55 + 1.90*dart)).Add(maths.V(0, .75+1.05*dart, 0))
}

// rapPursuitPose returns the predator centre, orientation and swim pose at seconds.
func rapPursuitPose(seconds float64) (maths.Vec, maths.Orientation, manufacture.MosasaurSkinPose) {
	course := rapPursuitPredator(seconds)
	travel := rapPursuitPredator(seconds + .03).Sub(rapPursuitPredator(seconds - .03))
	station := rapPursuitStation(seconds)
	groundSpeed := travel.Len() / .06
	turn := .19 + .31*math.Pow(math.Sin(station), 4)
	burst := maths.Smooth(1.5, 2.55, groundSpeed)
	pose := manufacture.MosasaurSkinPose{
		Stroke: manufacture.MosasaurTailStroke, Phase: .45 + 2*math.Pi*(.48*seconds+
			2.1*(station+.47-.128*seconds)), Amplitude: .24 + .19*burst, Steer: -turn,
	}
	direction := reefFishFacing(travel, .13*turn+.045*math.Sin(pose.Phase))
	return course, direction, pose
}

// Planned canopies flank the swim lane at adult scale. Their roots use
// the same survey as the existing reef plants.
var rapPursuitKelp = []shelfSite{
	{191.8, 253.3, .58}, {195.0, 252.9, .72}, {198.1, 252.2, .61}, {202.4, 252.9, .74},
	{205.1, 253.9, .64}, {209.3, 254.6, .66}, {212.0, 257.1, .57},
	{194.4, 261.8, .68}, {197.2, 262.3, .62}, {201.4, 261.8, .70}, {204.6, 263.4, .68},
	{207.8, 265.4, .74}, {211.1, 266.6, .61},
}

// buildMosasaurBlocking builds the skeletal pursuit blocking scene over the surveyed shelf.
func buildMosasaurBlocking(held values, _ io.Writer) (*Built, error) {
	world := thing.NewWorld()
	world.Sky = sky.Gradient{Horizon: maths.RGB(.026, .094, .123),
		Zenith: maths.RGB(.045, .15, .214), Ground: maths.RGB(.028, .062, .062)}
	main, err := emit.NewDistant(maths.V(.35, .9, .48), maths.RGB(2.4, 2.7, 2.8))
	if err != nil {
		return nil, err
	}
	world.Lamp(main)
	bed, err := hanauma.SurveyedBed()
	if err != nil {
		return nil, err
	}
	bed.Material = &thing.Material{Name: "surveyed seabed", Colour: maths.RGB(.095, .16, .16)}
	world.Add(bed)
	stone := &thing.Material{Name: "reef landmarks", Colour: maths.RGB(.14, .20, .22)}
	for _, site := range shelfRubble {
		root, err := shelfRoot(bed, site)
		if err != nil {
			return nil, err
		}
		world.Add(thing.Thing{Shape: shape.Sphere{Radius: site.scale * .62},
			Material: stone, Motion: thing.Still(maths.NewSubspace(root, maths.Identity, 1))})
	}

	var roots []maths.Vec
	var heights []float64
	for _, plant := range shelfPlants {
		root, err := shelfRoot(bed, plant.shelfSite)
		if err != nil {
			return nil, err
		}
		roots, heights = append(roots, root), append(heights, 12*plant.scale)
	}
	for _, site := range rapPursuitKelp {
		root, err := shelfRoot(bed, site)
		if err != nil {
			return nil, err
		}
		roots, heights = append(roots, root), append(heights, min(12*site.scale, -root.Y-1.05))
	}
	kelp := &thing.Material{Name: "kelp canopy proxies", Colour: maths.RGB(.12, .54, .30),
		Glow: maths.RGB(.015, .065, .029)}
	fish := &thing.Material{Name: "quarry school", Colour: maths.RGB(.9, .51, .068),
		Glow: maths.RGB(.40, .17, .025)}
	bones := &thing.Material{Name: "posed mosasaur skeleton", Colour: maths.RGB(.34, .72, .87),
		Glow: maths.RGB(.045, .16, .22)}
	fishShape, err := pursuitFishProxy()
	if err != nil {
		return nil, err
	}
	static := len(world.Things)
	view := held.choice("view")
	poseAt, schoolAt := rapPursuitPose, rapPursuitSchool
	if view == "pursuit" {
		poseAt, schoolAt = rapFastPredatorPose, rapFastSchool
	}
	advance := func(clock time.Duration) (maths.Subspace, error) {
		seconds := clock.Seconds()
		eye, angle := rapPursuitCamera(view, seconds)
		centre, heading, pose := poseAt(seconds)
		school := schoolAt(seconds)
		pose = poseRapGazeToward(pose, centre, heading, eye, angle, seconds, school)
		placement := maths.NewSubspace(centre, heading, 1)
		var animal []thing.Thing
		var err error
		if view == "pursuit" {
			animal, err = manufacture.MosasaurMotionProxy(pose, placement)
		} else {
			animal, err = manufacture.MosasaurSkin(pose, manufacture.MosasaurSkinOptions{
				Part: manufacture.MosasaurSkinBones,
			}, placement)
		}
		if err != nil {
			return eye, err
		}
		growth, err := pursuitKelpProxies(roots, heights, seconds)
		if err != nil {
			return eye, err
		}
		world.Things = world.Things[:static]
		world.Add(thing.Thing{Shape: growth, Material: kelp})
		for _, part := range animal {
			if view != "pursuit" {
				part.Material = bones
			}
			world.Add(part)
		}
		travel := schoolAt(seconds + .03).Sub(schoolAt(seconds - .03))
		facing := reefFishFacing(travel, .20*math.Sin(1.64*seconds))
		for index := range 23 {
			n := float64(index)
			a := n*2.399963 + .22*math.Sin(seconds*2+n*.6)
			radius := math.Sqrt((n + .5) / 23)
			weave := .15 * math.Sin(seconds*5+n*1.1)
			shapeAt := maths.V((float64(index%7)-3)*.42, radius*.67*math.Sin(a),
				radius*1.55*math.Cos(a)+weave)
			point := school.Add(facing.Out(shapeAt))
			memberFacing := facing
			if view == "pursuit" {
				point = rapFastSchoolMember(seconds, index)
				memberTravel := rapFastSchoolMember(seconds+.02, index).Sub(rapFastSchoolMember(seconds-.02, index))
				memberFacing = reefFishFacing(memberTravel, .32*math.Sin(n*.51+seconds*3.2))
			}
			world.Add(thing.Thing{Shape: fishShape, Material: fish, Motion: thing.Still(
				maths.NewSubspace(point, memberFacing, .84+.09*float64(index%4)))})
		}
		return eye, nil
	}
	eye, err := advance(0)
	return &Built{world: world, eye: eye, advance: advance, wide: func(clock time.Duration) float64 {
		_, wide := rapPursuitCamera(view, clock.Seconds())
		return wide
	}}, err
}

// rapPursuitCamera returns the camera placement and field of view for view at seconds.
func rapPursuitCamera(view string, seconds float64) (maths.Subspace, float64) {
	if view == "pursuit" {
		return rapFastPursuitCamera(seconds)
	}
	from, target := maths.V(201.1, -1.85, 279.4), maths.V(201.1, -6.4, 258.4)
	wide := 70.
	switch view {
	case "kelp":
		// Drift through the foreground plants while the animals overtake
		// the eye. The camera gains roughly half the distance they do.
		travel := max(0, seconds-2)
		from = maths.V(192.8+1.04*travel, -5.12+.14*travel, 269.8-.56*travel)
		target = maths.V(197.6+1.16*travel, -6.0, 256.9+.20*travel)
		wide = 77
	case "plan":
		from, target = maths.V(200.2, 25, 266.2), maths.V(200.2, -6, 260.2)
		wide = 67
	}
	return maths.NewSubspace(from, maths.LookAt(from, target), 1), wide * maths.Degree
}

// pursuitFishProxy builds a low-poly proxy mesh for a quarry school fish.
func pursuitFishProxy() (*shape.Mesh, error) {
	points := []maths.Vec{
		maths.V(.34, 0, 0), maths.V(-.29, 0, 0),
		maths.V(-.02, .125, 0), maths.V(-.02, 0, .065),
		maths.V(-.02, -.125, 0), maths.V(-.02, 0, -.065),
		maths.V(-.55, .16, .018), maths.V(-.55, -.16, -.018),
	}
	faces := [][3]int{{0, 2, 3}, {0, 3, 4}, {0, 4, 5}, {0, 5, 2},
		{1, 3, 2}, {1, 4, 3}, {1, 5, 4}, {1, 2, 5}, {1, 6, 7}}
	return shape.NewMesh(points, faces, nil, false)
}

// pursuitKelpProxies builds animated proxy kelp blades rooted at roots at seconds.
func pursuitKelpProxies(roots []maths.Vec, heights []float64, seconds float64) (*shape.Mesh, error) {
	var points []maths.Vec
	var faces [][3]int
	for index, root := range roots {
		height := heights[index]
		side := float64(index) * 2.399963
		lean := maths.V(math.Cos(side), 0, math.Sin(side))
		tipDrift := lean.Scale(.34 + .16*math.Sin(seconds*1.42+side))
		previous := root
		for level := 1; level <= 9; level++ {
			rise := float64(level) / 9
			joint := root.Add(maths.V(0, height*rise, 0)).Add(tipDrift.Scale(rise * rise))
			stem := maths.V(.046, 0, .036).Scale(1 - .55*rise)
			start := len(points)
			points = append(points, previous.Sub(stem), previous.Add(stem), joint.Add(stem), joint.Sub(stem))
			faces = append(faces, [3]int{start, start + 1, start + 2}, [3]int{start, start + 2, start + 3})
			previous = joint
			angle := side + float64(level)*2.4
			width := .11 * height * (1 - .42*rise)
			reach := maths.V(width*math.Cos(angle), .11+.21*math.Sin(angle+seconds*1.2), width*math.Sin(angle))
			start = len(points)
			points = append(points, joint, joint.Add(reach.Scale(.63)).Add(maths.V(0, .20, 0)),
				joint.Add(reach), joint.Add(reach.Scale(.60)).Add(maths.V(0, -.20, 0)))
			faces = append(faces, [3]int{start, start + 1, start + 2}, [3]int{start, start + 2, start + 3})
		}
	}
	return shape.NewMesh(points, faces, nil, false)
}
