package set

import (
	"math"

	gauges "github.com/slayer-engine/ninjafilm/film"
	"github.com/slayer-engine/scrith/film"
	yaml "gopkg.in/yaml.v3"
)

// CameraOptics describes a named camera's optical projection and physical
// recording gate. Focal length and both gate dimensions are in millimetres.
type CameraOptics struct {
	projection string
	focal      float64
	gate       gauges.Gauge
}

// Projection is the authored projection name.
func (optics CameraOptics) Projection() string { return optics.projection }

// Focal is the authored focal length, in millimetres.
func (optics CameraOptics) Focal() float64 { return optics.focal }

// Gate is the named Ninjafilm gauge used for framing.
func (optics CameraOptics) Gate() gauges.Gauge { return optics.gate }

// Wide is the horizontal field of view in radians at the requested raster
// aspect. The raster centre crops the gate to preserve square pixels.
func (optics CameraOptics) Wide(width, height int) float64 {
	gate := optics.gate
	if width > 0 && height > 0 {
		cropped := gate.Height() * float64(width) / float64(height)
		if cropped < gate.Width() {
			gate, _ = gauges.NewGauge(gate.Name(), cropped, gate.Height(), gate.Grain())
		}
	}
	if optics.projection == "equidistant" {
		return gate.Width() / optics.focal
	}
	return gauges.NewLens(optics.focal, gate, 1).Wide()
}

// Sensor is the renderer's ray generator for this optical framing.
func (optics CameraOptics) Sensor(width, height int) film.Sensor {
	wide := optics.Wide(width, height)
	if optics.projection == "equidistant" {
		return gauges.Fisheye{Wide: wide}
	}
	return film.Pinhole{Wide: wide}
}

// opticsStep reads the authored lens settings and resolves any named optical gauge.
func (reading reader) opticsStep(into *CameraOptics) step {
	return func(_, block *yaml.Node) error {
		var gauge string
		err := reading.keys(block, map[string]step{
			"projection": reading.word(&into.projection, "rectilinear", "equidistant"),
			"gauge":      reading.text(&gauge),
			"focal_mm":   reading.number(&into.focal, 0.01, 1e6),
		}, nil)
		if err != nil {
			return err
		}
		if err := reading.all(block, "camera optics", "projection", "gauge", "focal_mm"); err != nil {
			return err
		}
		into.gate, err = gauges.Shipped().Named(gauge)
		if err != nil {
			return reading.refuse(valueNode(block, "gauge"), "%v", err)
		}
		if into.projection == "equidistant" &&
			math.Hypot(into.gate.Width(), into.gate.Height())/(2*into.focal) >= math.Pi {
			return reading.refuse(block, "equidistant camera optics must see less than 360 degrees across the gate diagonal")
		}
		return nil
	}
}
