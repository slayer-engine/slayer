// Command cavitation writes bounded bubble and propeller-field scene blocks.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/slayerconfig"
	yaml "gopkg.in/yaml.v3"
)

var build, built, who, sessions string

// choices is the file of defaults, under the assets repository.
const choices = "models/propulsion/cavitation.yaml"

// main runs the tool and exits with the status it returns.
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run registers the verbs and dispatches the arguments to one of them.
func run(args []string, out, errs io.Writer) int {
	tool := pzm.New("cavitation", "bounded authored Alfa gas-sphere placements",
		pzm.Build(build), pzm.Built(built), pzm.Who(who), pzm.Sessions(sessions))
	facts := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	tool.Verb("cloud", verb.NoShort, "write a seeded scene sphere block",
		"Emit map-space spheres using a deterministic native constructor. These are authored gas inclusions, not solved cavitation or water transport. Defaults are in the assets file models/propulsion/cavitation.yaml.",
		"Example_cloud", facts, cloud,
		pzm.Value("count", verb.NoShort, "sphere count, 0..512; default 32"),
		pzm.Value("seed", verb.NoShort, "deterministic seed; default 7052026"),
		pzm.Value("speed-mps", verb.NoShort, "reference boat speed; default 20"),
		pzm.Value("trail-seconds", verb.NoShort, "authored trail duration; default 1.4"),
		pzm.Value("rise-mps", verb.NoShort, "chosen rise rate; default 3"),
		pzm.Value("length-m", verb.NoShort, "craft length; default 81.4"),
		pzm.Value("screw-aft-m", verb.NoShort, "screw distance aft of bow; default 79.6"),
		pzm.Value("screw-offset-m", verb.NoShort, "gap after screw; default 0.8"),
		pzm.Value("screw-up-m", verb.NoShort, "screw axis above keel; default 4.75"),
		pzm.Value("spread-m", verb.NoShort, "maximum lateral spread; default 3.4"),
		pzm.Value("radius-min-m", verb.NoShort, "minimum sphere radius; default 0.18"),
		pzm.Value("radius-max-m", verb.NoShort, "maximum sphere radius; default 0.6"),
		pzm.Value("east-m", verb.NoShort, "craft map east coordinate; default -1500"),
		pzm.Value("north-m", verb.NoShort, "craft map north coordinate; default 0"),
		pzm.Value("keel-up-m", verb.NoShort, "keel map up coordinate; default -18.24"),
		pzm.Value("heading-deg", verb.NoShort, "clockwise from north; default 340"))
	tool.Verb("field", verb.NoShort, "write an opt-in propeller-tip vapor field",
		"Emit one bounded analytic density field. RPM, pressure deficit and recovery are chosen shot controls; they do not establish Alfa cavitation onset or solve fluid motion. Defaults are in the assets file models/propulsion/cavitation.yaml.",
		"Example_field", facts, field,
		pzm.Value("east-m", verb.NoShort, "propeller-axis map east; Alfa preset -1486.6954"),
		pzm.Value("north-m", verb.NoShort, "propeller-axis map north; Alfa preset -36.554"),
		pzm.Value("up-m", verb.NoShort, "propeller-axis map up; Alfa preset -55.25"),
		pzm.Value("axis-east", verb.NoShort, "downstream map east component; default 0.342"),
		pzm.Value("axis-north", verb.NoShort, "downstream map north component; default -0.94"),
		pzm.Value("axis-up", verb.NoShort, "downstream map up component; default 0"),
		pzm.Value("tip-radius-m", verb.NoShort, "chosen Alfa model radius; default 2.1"),
		pzm.Value("blades", verb.NoShort, "propeller blade count, 1..16; Alfa default 5"),
		pzm.Value("rpm", verb.NoShort, "chosen phase rate; default 300"),
		pzm.Value("slipstream-mps", verb.NoShort, "chosen convection speed; default 20"),
		pzm.Value("length-m", verb.NoShort, "maximum downstream field length; default 40"),
		pzm.Value("core-radius-m", verb.NoShort, "chosen filament core; default 0.2"),
		pzm.Value("density-per-m", verb.NoShort, "chosen density coefficient; default 0.8"),
		pzm.Value("fragment-scale-m", verb.NoShort, "advected cavity breakup scale; default 0.5"),
		pzm.Value("fragment-contrast", verb.NoShort, "density breakup0..1; default0 leaves continuous cores"),
		pzm.Value("fragment-seed", verb.NoShort, "deterministic breakup seed; default705"),
		pzm.Value("pressure-deficit-pa", verb.NoShort, "chosen visual pressure margin; default 12000"),
		pzm.Value("recovery-pa-per-m", verb.NoShort, "chosen recovery gradient; default 600"))
	return tool.RunWith(args, os.Stdin, out, errs)
}

// defaults is the file of choices: the gas-sphere trail and the vapor field.
type defaults struct {
	Cloud struct {
		Config manufacture.CavitationConfig `yaml:"config"`
		Pose   manufacture.CavitationPose   `yaml:"pose"`
	} `yaml:"cloud"`
	Field manufacture.PropellerFieldConfig `yaml:"field"`
}

// assetsRoot is the assets repository: SLAYER_ASSETS where the environment
// holds it, and otherwise the settings file's assets key.
func assetsRoot() (string, error) {
	if root := os.Getenv(slayerconfig.AssetsVariable); root != "" {
		return root, nil
	}
	settings, _, err := slayerconfig.Read()
	if err != nil {
		return "", err
	}
	if settings.Assets == "" {
		return "", fmt.Errorf("the defaults are in the assets repository: "+
			"set %s or the assets setting", slayerconfig.AssetsVariable)
	}
	return settings.Assets, nil
}

// loadDefaults reads the assets file of choices, refusing a key it does not
// know.
func loadDefaults() (defaults, error) {
	var loaded defaults
	root, err := assetsRoot()
	if err != nil {
		return loaded, err
	}
	raw, err := os.ReadFile(filepath.Join(root, choices))
	if err != nil {
		return loaded, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&loaded); err != nil {
		return loaded, fmt.Errorf("%s: %w", choices, err)
	}
	return loaded, nil
}

// field writes the vapor-cavity block, with each value defaulted.
func field(call pzm.Call) error {
	if len(call.Args()) != 0 {
		return errors.New("field takes values only; positional arguments are not accepted")
	}
	loaded, err := loadDefaults()
	if err != nil {
		return err
	}
	config := &loaded.Field
	for _, item := range []struct {
		name string
		to   *float64
	}{
		{"fragment-scale-m", &config.FragmentScaleM},
		{"fragment-contrast", &config.FragmentContrast},
		{"east-m", &config.EastM}, {"north-m", &config.NorthM},
		{"up-m", &config.UpM}, {"axis-east", &config.AxisEast},
		{"axis-north", &config.AxisNorth}, {"axis-up", &config.AxisUp},
		{"tip-radius-m", &config.TipRadiusM}, {"rpm", &config.RPM},
		{"slipstream-mps", &config.SlipstreamMPS},
		{"length-m", &config.LengthM}, {"core-radius-m", &config.CoreRadiusM},
		{"density-per-m", &config.DensityPerM},
		{"pressure-deficit-pa", &config.PressureDeficitPa},
		{"recovery-pa-per-m", &config.RecoveryPaPerM},
	} {
		*item.to, err = value(call, item.name, *item.to)
		if err != nil {
			return err
		}
	}
	if call.Given("blades") {
		config.Blades, err = strconv.Atoi(call.Value("blades"))
		if err != nil {
			return errors.New("blades takes a whole number from 1 to 16")
		}
	}
	if call.Given("fragment-seed") {
		config.FragmentSeed, err = strconv.ParseUint(call.Value("fragment-seed"), 10, 64)
		if err != nil {
			return errors.New("fragment-seed takes a whole number from 0 to 2^53")
		}
	}
	block, err := manufacture.PropellerFieldBlock(*config)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(call.Out(), block)
	return err
}

// cloud writes a seeded block of authored gas spheres.
func cloud(call pzm.Call) error {
	if len(call.Args()) != 0 {
		return errors.New("cloud takes values only; positional arguments are not accepted")
	}
	loaded, err := loadDefaults()
	if err != nil {
		return err
	}
	config, pose := &loaded.Cloud.Config, &loaded.Cloud.Pose
	for _, item := range []struct {
		name string
		to   *float64
	}{
		{"speed-mps", &config.SpeedMPS},
		{"trail-seconds", &config.TrailSeconds},
		{"rise-mps", &config.RiseMPS},
		{"length-m", &config.LengthM},
		{"screw-aft-m", &config.ScrewAftM},
		{"screw-offset-m", &config.ScrewOffsetM},
		{"screw-up-m", &config.ScrewUpM},
		{"spread-m", &config.SpreadM},
		{"radius-min-m", &config.RadiusMinM},
		{"radius-max-m", &config.RadiusMaxM},
		{"east-m", &pose.EastM},
		{"north-m", &pose.NorthM},
		{"keel-up-m", &pose.KeelUpM},
		{"heading-deg", &pose.HeadingDegrees},
	} {
		*item.to, err = value(call, item.name, *item.to)
		if err != nil {
			return err
		}
	}
	if call.Given("count") {
		config.Count, err = strconv.Atoi(call.Value("count"))
		if err != nil {
			return fmt.Errorf("--count needs a whole number: %w", err)
		}
	}
	if call.Given("seed") {
		config.Seed, err = strconv.ParseInt(call.Value("seed"), 10, 64)
		if err != nil {
			return fmt.Errorf("--seed needs a signed integer: %w", err)
		}
	}
	block, err := manufacture.CavitationSphereBlock(*config, *pose)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(call.Out(), block)
	return err
}

// value reads a finite number from the named flag, or the fallback when
// the flag is not given.
func value(call pzm.Call, name string, fallback float64) (float64, error) {
	if !call.Given(name) {
		return fallback, nil
	}
	parsed, err := strconv.ParseFloat(call.Value(name), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("--%s needs a finite number", name)
	}
	return parsed, nil
}
