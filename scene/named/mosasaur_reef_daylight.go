package named

import (
	"fmt"
	"math"
	"os"
	"sync"
	"time"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/diskcache"
	"github.com/slayer-engine/scrith/elements/air"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/slayerconfig"
	"github.com/slayer-engine/slayer/scene/daylight"
	"github.com/slayer-engine/slayer/sources"
)

// Hanauma daylight combines a dated solar position at the survey site with
// the Earth atmosphere solver and pinned solar spectrum.
func hanaumaDaylight(world *thing.World, particlePhase, reducedSamples bool) (*thing.Material, error) {
	light, err := hanaumaAir()
	if err != nil {
		return nil, err
	}
	world.Sky = light.sky
	world.Lamp(light.sun)
	medium, index, composition, err := hanaumaWater(particlePhase, reducedSamples)
	if err != nil {
		return nil, err
	}
	return &thing.Material{
		Name: "Hanauma survey water", Through: 1, Gloss: 1, Index: index,
		ClearMedium: medium, WaterComposition: composition,
	}, nil
}

type reefAir struct {
	sky *air.Sky
	sun emit.Distant
}

var hanaumaAir = sync.OnceValues(func() (reefAir, error) {
	// The EPA station's 4 m downwelling PAR reading was at 11:36 HST.
	at := time.Date(2006, time.September, 5, 11, 36, 0, 0, time.FixedZone("HST", -10*3600))
	sun, err := daylight.Sun(21.266040, -157.693620, at)
	if err != nil {
		return reefAir{}, err
	}
	azimuth, altitude := sun.Azimuth*maths.Degree, sun.Altitude*maths.Degree
	way := maths.V(math.Sin(azimuth)*math.Cos(altitude),
		math.Sin(altitude), -math.Cos(azimuth)*math.Cos(altitude))
	list, err := sources.Read("sources.yaml")
	if err != nil {
		return reefAir{}, err
	}
	pin, exists := list.Find(air.SunSource)
	if !exists {
		return reefAir{}, fmt.Errorf("hanauma sky: sources.yaml needs %s", air.SunSource)
	}
	shelf, err := sources.Here()
	if err != nil {
		return reefAir{}, err
	}
	path, err := sources.NewShelf(shelf, nil).Reads(pin, "", "")
	if err != nil {
		return reefAir{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return reefAir{}, err
	}
	defer file.Close()
	spectrum, err := air.ReadSun(file)
	if err != nil {
		return reefAir{}, err
	}
	earth, err := air.Named("earth", spectrum)
	if err != nil {
		return reefAir{}, err
	}
	// The first lighting study uses a fixed preview photon budget.
	earth.Photons = 1_000_000
	plan, err := air.NewPlan(earth, 0)
	if err != nil {
		return reefAir{}, err
	}
	fields, err := hanaumaAirFields(plan)
	if err != nil {
		return reefAir{}, err
	}
	exposure, err := air.Meter(fields, way)
	if err != nil {
		return reefAir{}, err
	}
	sky, err := air.NewSky(fields, way, exposure)
	if err != nil {
		return reefAir{}, err
	}
	lamp, err := emit.NewDistant(way, air.DirectSun(fields, way, exposure))
	return reefAir{sky, lamp}, err
})

// hanaumaAirFields loads cached Earth air fields or solves and caches them.
func hanaumaAirFields(plan air.Plan) (*air.Fields, error) {
	home, err := diskcache.Home(slayerconfig.LookupEnv)
	if err != nil {
		return plan.Solve()
	}
	kind, err := diskcache.KindNamed("air-fields")
	if err != nil {
		return plan.Solve()
	}
	store, err := diskcache.Open(home, kind)
	if err != nil {
		return plan.Solve()
	}
	key := plan.Keyed(diskcache.NewKey(kind))
	if hit, err := store.Get(key); err == nil && hit.Found() {
		if fields, err := air.FieldsFromBytes(hit.Payload()); err == nil {
			return fields, nil
		}
	}
	fields, err := plan.Solve()
	if err == nil {
		_ = store.Put(key, fields.Bytes())
	}
	return fields, err
}

// hanaumaWater constructs the Hānauma water medium, refractive index and composition metadata.
func hanaumaWater(particlePhase, reducedSamples bool) (*thing.ClearMedium, float64, *materials.WaterComposition, error) {
	const fieldPaper = "Smith et al. 2016, Hanauma Bay AUV, figs. 10–12 (https://doi.org/10.1016/j.csr.2016.01.004)"
	const optics = "Pope and Fry pure-water absorption; Morel and Maritorena Case 1 particles at representative Hanauma Bay chlorophyll (Smith et al. 2016)"
	const salinity, temperature, chlorophyll = 35.17, 24., .12
	composition, err := materials.NewWaterComposition(&materials.WaterObservation{
		Value: salinity, Source: fieldPaper, Qualifier: "representative salinity from the plotted near-bed observations",
	}, nil, nil)
	if err != nil {
		return nil, 0, nil, err
	}
	// The renderer keeps 610, 550 and 465 nm. Use the transport
	// reduction of the earlier kelp-lighting control or retain its
	// full particle coefficient with a forward phase.
	const petzoldG = .924 // Mobley, Oceanic Optics, §6.6.
	scale, phase := 1., petzoldG
	phaseSource := "; Henyey–Greenstein with the Petzold average-particle asymmetry"
	if !particlePhase {
		scale, phase = 1-petzoldG, 0
		phaseSource = "; particle scattering scaled by 1-g"
	}
	scattering550 := scale * .3 * math.Pow(chlorophyll, .62)
	scatter := maths.RGB(scattering550*550/610, scattering550, scattering550*550/465)
	pathCells, skyDirections := 8, 4
	if reducedSamples {
		pathCells, skyDirections = 4, 2
	}
	medium, err := thing.NewClearMediumWithScattering("Hanauma survey water",
		maths.RGB(.2644, .0565, .01011), scatter, phase, 1, pathCells, 48)
	if err != nil {
		return nil, 0, nil, err
	}
	medium, err = medium.WithWaterComposition(composition, optics+phaseSource)
	if err != nil {
		return nil, 0, nil, err
	}
	medium, err = medium.WithDiffuseSkyInscatter(skyDirections)
	// Quan–Fry's published fit ends at salinity 35.
	index := oceantex.Index(min(35, salinity), temperature, 550)
	return medium, index, composition, err
}
