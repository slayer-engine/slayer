// Package bdo finds the big dumb objects slayer draws, in the models
// folder of the assets repository, and makes them with manufactory's
// constructors. A BDO is a thing of science fiction that promises no
// realism: its constructor is parametric and holds no one's numbers, and
// the yaml that gives the exact one we like is data, in
// <assets>/models/bdo/<name>/.
//
// The assets repository is found by the assets key of slayer's settings
// file, which slayerconfig reads; there is no environment variable for it.
// When the key is not there, or the files are not where it points, the
// refusal names the key and the settings file.
package bdo

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/slayer-engine/manufactory/bdo/lantern"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/slayerconfig"
	yaml "gopkg.in/yaml.v3"
)

// ModelsFolder is where models are, under the assets root; BDOFolder is
// where the big dumb objects are, under the models folder.
const (
	ModelsFolder = "models"
	BDOFolder    = "bdo"
)

// the files of the lantern called zappy, in its folder
const (
	lanternFolder = "lantern"
	zappyNumbers  = "zappy.yaml"
	zappyChannels = "zappy-channels.yaml"
)

// ErrNoAssets is a refusal because slayer was not told where the assets
// repository is, or the files are not there.
const ErrNoAssets refusal = "bdo: the assets repository is not found"

// refusal is a refusal of this package, held as a constant so that no one
// can assign it.
type refusal string

// Error is the refusal's words.
func (r refusal) Error() string { return string(r) }

// Zappy is the lantern we like, read from the assets repository the
// settings file names and made by manufactory's constructor. It reads
// each time it is called; a caller that wants it often keeps it. The
// channels are the caller's own to change.
func Zappy() (lantern.Design, error) {
	settings, found, err := slayerconfig.Read()
	if err != nil {
		return lantern.Design{}, err
	}
	path, err := slayerconfig.Path()
	if err != nil {
		return lantern.Design{}, err
	}
	if !found {
		if assets := os.Getenv(slayerconfig.AssetsVariable); assets != "" {
			return ZappyFrom(slayerconfig.Settings{Assets: assets},
				slayerconfig.AssetsVariable)
		}
		return lantern.Design{}, fmt.Errorf("%w: there is no settings "+
			"file at %s; it needs a line %s", ErrNoAssets, path, assetsLine)
	}
	return ZappyFrom(settings, path)
}

// assetsLine is the line of the settings file that names the assets
// repository, as an example.
const assetsLine = `"assets /absolute/path/to/the/assets/checkout"`

// ZappyFrom is Zappy for settings already read from the file at path,
// which it names when the assets key is missing or what it points at has
// not the lantern.
func ZappyFrom(settings slayerconfig.Settings,
	path string) (lantern.Design, error) {
	if settings.Assets == "" {
		return lantern.Design{}, fmt.Errorf("%w: the settings file %s has "+
			"no assets key; it needs a line %s", ErrNoAssets, path,
			assetsLine)
	}
	folder := filepath.Join(settings.Assets, ModelsFolder, BDOFolder,
		lanternFolder)
	design, err := lanternIn(folder)
	if err != nil {
		return lantern.Design{}, fmt.Errorf("%w: the assets key of the "+
			"settings file %s is %s, and the lantern is not read from "+
			"%s: %w", ErrNoAssets, path, settings.Assets, folder, err)
	}
	return design, nil
}

// lanternIn is the lantern its folder holds: zappy.yaml's numbers and
// zappy-channels.yaml's channels, made by the constructor.
func lanternIn(folder string) (lantern.Design, error) {
	raw, err := os.ReadFile(filepath.Join(folder, zappyNumbers))
	if err != nil {
		return lantern.Design{}, err
	}
	read, err := numbers.Read(zappyNumbers, raw)
	if err != nil {
		return lantern.Design{}, err
	}
	raw, err = os.ReadFile(filepath.Join(folder, zappyChannels))
	if err != nil {
		return lantern.Design{}, err
	}
	var file struct {
		Channels []lantern.ChannelSpec `yaml:"channels"`
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return lantern.Design{}, fmt.Errorf("%s: %w", zappyChannels, err)
	}
	return designOf(read, file.Channels)
}

// designOf is the lantern the numbers and channels describe, or the
// first number it lacks, or why the constructor refuses it.
func designOf(read numbers.Numbers,
	channels []lantern.ChannelSpec) (lantern.Design, error) {
	taken := &taking{read: read}
	design := lantern.Design{Beamed: lantern.Beamed{
		Radius: taken.value("radius"), Kelvin: taken.value("kelvin"),
		Green: taken.value("green"), Orbits: int(taken.value("orbits")),
		Panels: int(taken.value("panels")), Turn: taken.seconds("turn"),
		Fastest: taken.seconds("fastest"), Tumble: taken.seconds("tumble"),
		Wide: taken.value("band-width"), Narrowest: taken.value("narrowest"),
		Spread: taken.value("spread"), Wear: taken.value("wear"),
		Glass: taken.value("glass"), Glare: taken.value("glare"),
		Axis: taken.axis(), Beams: taken.beams(),
		Shell: taken.value("shell"), LiningGap: taken.value("lining-gap"),
		Beyond: taken.value("beams-beyond"), Materials: taken.materials()},
		Channels: slices.Clone(channels)}
	if taken.err != nil {
		return lantern.Design{}, taken.err
	}
	return lantern.New(design)
}

// taking reads named numbers and keeps the first one it could not find.
type taking struct {
	read numbers.Numbers
	err  error
}

// value is the number of that name, or zero and a kept error.
func (taken *taking) value(name string) float64 {
	number, err := taken.read.Get(name)
	if err != nil {
		if taken.err == nil {
			taken.err = fmt.Errorf("%s: %w", zappyNumbers, err)
		}
		return 0
	}
	return number.Value()
}

// seconds is the number of that name as a time in seconds.
func (taken *taking) seconds(name string) time.Duration {
	return time.Duration(taken.value(name) * float64(time.Second))
}

// axis is the beams' mean spin axis.
func (taken *taking) axis() maths.Vec {
	return maths.V(taken.value("axis-x"), taken.value("axis-y"),
		taken.value("axis-z"))
}

// beams are the beams' shape and motion.
func (taken *taking) beams() lantern.Beams {
	return lantern.Beams{Width: taken.value("beam-width"),
		Soft: taken.value("beam-soft"), Offset: taken.value("beam-offset"),
		Tilt: taken.value("beam-tilt"), Cone: taken.value("beam-cone"),
		Spin:    taken.seconds("beam-spin"),
		Precess: taken.seconds("beam-precess")}
}

// materials are what the panels are made of.
func (taken *taking) materials() lantern.Materials {
	return lantern.Materials{Metal: taken.paint("metal"),
		MetalIndex: taken.value("metal-index"), Glass: taken.paint("glass")}
}

// paint is the surface whose numbers are named for it: its red, green,
// blue and gloss.
func (taken *taking) paint(name string) lantern.Paint {
	return lantern.Paint{Colour: maths.RGB(taken.value(name+"-red"),
		taken.value(name+"-green"), taken.value(name+"-blue")),
		Gloss: taken.value(name + "-gloss")}
}
