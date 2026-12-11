package main

import (
	"bytes"
	"fmt"
	"slices"

	yaml "gopkg.in/yaml.v3"
)

type platformFrame struct {
	Up    [3]float64 `json:"up" yaml:"up,flow"`
	North [3]float64 `json:"north" yaml:"north,flow"`
}

type platformLength struct {
	Value float64 `yaml:"value"`
	Unit  string  `yaml:"unit"`
}

type platformPosition struct {
	East  platformLength `yaml:"east"`
	North platformLength `yaml:"north"`
	Up    platformLength `yaml:"up"`
}

type platformActorYAML struct {
	Body       string           `yaml:"body"`
	Kind       string           `yaml:"kind"`
	Seed       uint64           `yaml:"seed"`
	Complexity string           `yaml:"complexity"`
	Position   platformPosition `yaml:"position"`
	Frame      platformFrame    `yaml:"surface-frame"`
}

type platformBoxYAML struct {
	Body     string        `yaml:"body"`
	Material string        `yaml:"material"`
	Middle   [3]float64    `yaml:"middle,flow"`
	Size     [3]float64    `yaml:"size,flow"`
	Frame    platformFrame `yaml:"surface-frame"`
	Source   string        `yaml:"source"`
}

type platformSpotYAML struct {
	At          [3]float64 `json:"at" yaml:"at,flow"`
	Aim         [3]float64 `json:"aim" yaml:"aim,flow"`
	Cone        float64    `json:"cone" yaml:"cone"`
	Soft        float64    `json:"soft" yaml:"soft"`
	Temperature float64    `json:"temperature" yaml:"temperature"`
	Strength    float64    `json:"strength" yaml:"strength"`
	Source      string     `json:"source" yaml:"source"`
}

type platformCameraLocation struct {
	Body string     `yaml:"body"`
	At   [3]float64 `yaml:"at,flow"`
}

type platformCameraOrientation struct {
	Look [3]float64 `yaml:"look_at,flow"`
	Up   [3]float64 `yaml:"up,flow"`
}

type platformCameraYAML struct {
	Title       string                    `yaml:"title"`
	Location    platformCameraLocation    `yaml:"location"`
	Orientation platformCameraOrientation `yaml:"orientation"`
	Wide        float64                   `yaml:"wide"`
}

// Preserve every source node in place and append uniquely named trial
// assets. The original source and all relative profile paths stay intact.
func platformSet(source []byte, report cityPlanReport) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(source, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 {
		return nil, fmt.Errorf("platform trial needs one set document")
	}
	scene := mappingValue(doc.Content[0], "scene")
	if scene == nil {
		return nil, fmt.Errorf("platform trial needs a scene mapping")
	}
	things := ensureMapping(ensureMapping(scene, "set"), "things")
	cameras := ensureMapping(scene, "cameras")
	world := ensureMapping(scene, "world")
	materials := ensureMapping(world, "materials")
	boxes := ensureMapping(world, "boxes")
	const artisticSource = "eye"
	if err := appendYAML(materials, platformMaterial, map[string]any{
		"colour": map[string][3]float64{"srgb_linear": {.20, .225, .18}},
		"source": artisticSource,
	}); err != nil {
		return nil, err
	}
	for _, platform := range report.PlatformTrial {
		if err := appendPlatform(things, boxes, cameras, report.Plan, platform, artisticSource); err != nil {
			return nil, err
		}
		if platform.PreviewKey != nil {
			if err := appendYAML(ensureMapping(world, "spots"), platform.Name+"-artistic-preview-key", platform.PreviewKey); err != nil {
				return nil, err
			}
		}
	}
	root := doc.Content[0]
	note := fmt.Sprintf("Artificial platform trial. Cities use artificial pads as foundations.\nSource set sha256 %s\nPlanning terrain sha256 %s", report.SourceDigest, report.WindowDigest)
	if root.HeadComment != "" {
		note = root.HeadComment + "\n" + note
	}
	root.HeadComment = note
	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return nil, err
	}
	return buffer.Bytes(), encoder.Close()
}

// appendPlatform adds the platform’s placed geometry and inspection cameras to the set tree.
func appendPlatform(things, boxes, cameras *yaml.Node, plan cityPlan, platform cityPlatform, source string) error {
	at := platform.CityOrigin
	actor := platformActorYAML{Body: plan.Body, Kind: plan.Kind, Seed: platform.ObjectSeed,
		Complexity: "quick", Position: platformPosition{
			East: platformLength{at[0], "m"}, North: platformLength{at[1], "m"}, Up: platformLength{at[2], "m"},
		}, Frame: platform.Frame}
	if err := appendYAML(things, platform.Name+"-city", actor); err != nil {
		return err
	}
	footing := platformBoxYAML{Body: plan.Body, Material: platformMaterial, Middle: platform.PlatformMiddle,
		Size: platform.PlatformSize, Frame: platform.Frame, Source: source}
	if err := appendYAML(boxes, platform.Name+"-pad", footing); err != nil {
		return err
	}
	title := "Artificial platform trial at a generated city site"
	if platform.Assigned != "" {
		title = "Artificial platform trial at explicit assignment " + platform.Assigned
		if slices.Contains(platform.Warnings, "wet_footprint") {
			title += " with a wet planning footprint"
		}
	}
	return appendYAML(cameras, platform.Name+"-view", platformCameraYAML{
		Title: title, Location: platformCameraLocation{Body: plan.Body, At: platform.CameraAt},
		Orientation: platformCameraOrientation{Look: at, Up: platform.Frame.Up}, Wide: 56,
	})
}

// mappingValue looks up a scalar key in a YAML mapping.
func mappingValue(made *yaml.Node, key string) *yaml.Node {
	for index := 0; index+1 < len(made.Content); index += 2 {
		if made.Content[index].Value == key {
			return made.Content[index+1]
		}
	}
	return nil
}

// ensureMapping returns or creates the named nested mapping.
func ensureMapping(parent *yaml.Node, key string) *yaml.Node {
	if found := mappingValue(parent, key); found != nil {
		return found
	}
	child := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	parent.Content = append(parent.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, child)
	return child
}

// appendYAML encodes a value as a new named entry in the target mapping.
func appendYAML(parent *yaml.Node, name string, value any) error {
	if parent.Kind != yaml.MappingNode {
		return fmt.Errorf("platform trial: %s needs a source mapping", name)
	}
	if mappingValue(parent, name) != nil {
		return fmt.Errorf("platform trial would replace authored name %q", name)
	}
	var made yaml.Node
	if err := made.Encode(value); err != nil {
		return err
	}
	parent.Content = append(parent.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}, &made)
	return nil
}
