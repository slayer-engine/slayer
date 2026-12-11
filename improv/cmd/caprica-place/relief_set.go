package main

import (
	"bytes"
	"fmt"

	yaml "gopkg.in/yaml.v3"
)

type reliefPatchYAML struct {
	Body     string        `yaml:"body"`
	Material string        `yaml:"material"`
	Radius   float64       `yaml:"radius"`
	West     float64       `yaml:"west"`
	North    float64       `yaml:"north"`
	Step     float64       `yaml:"step"`
	Digest   string        `yaml:"grid-sha256"`
	Heights  [][]float64   `yaml:"heights,flow"`
	Frame    platformFrame `yaml:"surface-frame"`
	Source   string        `yaml:"source"`
}

// reliefSet adds the planned relief patches to a copy of the authored scene.
func reliefSet(source []byte, report cityPlanReport) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(source, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 {
		return nil, fmt.Errorf("relief trial needs one set document")
	}
	root := doc.Content[0]
	scene := mappingValue(root, "scene")
	if scene == nil {
		return nil, fmt.Errorf("relief trial needs a scene mapping")
	}
	world := ensureMapping(scene, "world")
	if err := appendYAML(ensureMapping(world, "materials"), reliefName, map[string]any{
		"colour": map[string][3]float64{"srgb_linear": {.22, .29, .16}}, "source": "eye",
	}); err != nil {
		return nil, err
	}
	trial := report.ReliefTrial
	grid := trial.Grid
	patch := reliefPatchYAML{Body: report.Plan.Body, Material: reliefName,
		Radius: report.BodyRadius, West: grid.West, North: grid.North, Step: grid.Step,
		Digest: trial.GridDigest, Heights: grid.Heights, Frame: trial.Frame, Source: "eye"}
	if err := appendYAML(ensureMapping(world, "relief-patches"), reliefName, patch); err != nil {
		return nil, err
	}
	if trial.Key != nil {
		if err := appendYAML(ensureMapping(world, "spots"), reliefName+"-artistic-preview-key", trial.Key); err != nil {
			return nil, err
		}
	}
	title := "Sampled relief trial at a planned city site"
	if trial.Grade != nil {
		title = "Sampled relief with an explicit cut-and-fill city grade"
		site := trial.Grade
		at := site.CityAt
		actor := platformActorYAML{Body: report.Plan.Body, Kind: report.Plan.Kind, Seed: site.ObjectSeed,
			Complexity: "quick", Position: platformPosition{
				East: platformLength{at[0], "m"}, North: platformLength{at[1], "m"}, Up: platformLength{at[2], "m"},
			}, Frame: site.CityFrame}
		if err := appendYAML(ensureMapping(ensureMapping(scene, "set"), "things"), "site-trial-graded-city", actor); err != nil {
			return nil, err
		}
	}
	if err := appendYAML(ensureMapping(scene, "cameras"), "site-trial-relief-view", platformCameraYAML{
		Title: title, Location: platformCameraLocation{Body: report.Plan.Body, At: trial.CameraAt},
		Orientation: platformCameraOrientation{Look: trial.CameraLook, Up: trial.CameraUp}, Wide: 62,
	}); err != nil {
		return nil, err
	}
	note := fmt.Sprintf("Sampled local relief trial with the original opaque reference sphere.\nSource set sha256 %s\nPlanning grid sha256 %s\nRendered grid sha256 %s",
		report.SourceDigest, report.WindowDigest, trial.GridDigest)
	if root.HeadComment != "" {
		note = root.HeadComment + "\n" + note
	}
	root.HeadComment = note
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return nil, err
	}
	return output.Bytes(), encoder.Close()
}
