package caprica

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"

	"github.com/slayer-engine/slayer/vaults/authoring"
	"gopkg.in/yaml.v3"
)

// The scene keys a shot's when writes, by the names the set reader
// reads them under.
const (
	dateKey      = "date"
	timeOfDayKey = "timeofday"
	offsetKey    = "utc-offset"
)

// shot is the scene source with a view's when written over its date,
// clock time and clock offset, as the scene keys of those names. The set
// reader then works the sun from them as it would from the same keys in
// the file, and refuses what it would refuse there. A shot needs a scene
// file of one YAML document with a location, and refuses one that says
// its sun's azimuth or altitude.
func shot(source []byte, when authoring.When) ([]byte, error) {
	file, err := oneDocument(source)
	if err != nil {
		return nil, err
	}
	scene := sceneBlock(file)
	if scene == nil {
		return nil, errors.New("a view's when needs a scene block to write over")
	}
	if child(scene, "location") == nil {
		return nil, errors.New("a view's when works the sun from the " +
			"scene's location, and this scene has none")
	}
	if sun := child(scene, "sun"); child(sun, "azimuth") != nil ||
		child(sun, "altitude") != nil {
		return nil, errors.New("a view's when works the sun, and this " +
			"scene says its sun's azimuth and altitude")
	}
	put(scene, dateKey, &yaml.Node{Kind: yaml.ScalarNode, Tag: textTag,
		Style: yaml.DoubleQuotedStyle, Value: when.Date})
	put(scene, timeOfDayKey, number(strconv.Itoa(*when.TimeOfDay)))
	offset := &yaml.Node{Kind: yaml.MappingNode}
	put(offset, "value", number(strconv.FormatFloat(*when.Offset.Value,
		shortestFormat, shortestPrecision, bitsOfFloat)))
	put(offset, "unit", &yaml.Node{Kind: yaml.ScalarNode, Tag: textTag,
		Value: when.Offset.Unit})
	put(scene, offsetKey, offset)
	return yaml.Marshal(file)
}

// oneDocument is the scene file's one YAML document. A file of more is
// refused: the overlay would write over the first and drop the rest.
func oneDocument(source []byte) (*yaml.Node, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	var file yaml.Node
	if err := decoder.Decode(&file); err != nil {
		return nil, err
	}
	if err := decoder.Decode(&yaml.Node{}); err != io.EOF {
		return nil, errors.New("a view's when needs a scene file of one " +
			"YAML document, and this one has more")
	}
	return &file, nil
}

// shotMoment is a view's scene and when, the unit CheckShots reads once.
type shotMoment struct {
	scene  authoring.AssetPath
	date   string
	clock  int
	offset float64
	unit   string
}

// CheckShots holds every view's when to the scene it names, as drawing
// that view would: written over the scene, which the set reader then
// reads, refusing a date, clock time or offset the scene keys refuse.
// Each scene and moment is read once. A when needs a bundle to read from.
func CheckShots(doc authoring.Document) error {
	checked := make(map[shotMoment]bool)
	for _, key := range slices.Sorted(maps.Keys(doc.Cameras)) {
		camera := doc.Cameras[key]
		if camera.When == nil {
			continue
		}
		if doc.Files == nil {
			return fmt.Errorf("view %q says a when, and the document "+
				"carries no scene files to write it over", key)
		}
		at := shotMoment{camera.Scene, camera.When.Date, *camera.When.TimeOfDay,
			*camera.When.Offset.Value, camera.When.Offset.Unit}
		if checked[at] {
			continue
		}
		if _, _, err := readBundledScene(doc, camera.Scene, true, camera.When); err != nil {
			return fmt.Errorf("view %q: %w", key, err)
		}
		checked[at] = true
	}
	return nil
}

// textTag is YAML's tag for text.
const textTag = "!!str"

// A float is written in the fewest digits that read back as the same
// float64, so the set reads the offset the view says, to the bit.
const (
	shortestFormat    = 'g'
	shortestPrecision = -1
	bitsOfFloat       = 64
)

// number is a plain scalar with no tag, which the set reader reads as the
// number it says, as it reads a number written in the file.
func number(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
}

// sceneBlock is the file's scene mapping, or nil where it has none.
func sceneBlock(file *yaml.Node) *yaml.Node {
	if file.Kind != yaml.DocumentNode || len(file.Content) != 1 {
		return nil
	}
	scene := child(file.Content[0], "scene")
	if scene == nil || scene.Kind != yaml.MappingNode {
		return nil
	}
	return scene
}

// child is the value of key in a mapping, or nil where the mapping is
// nil, is not a mapping, or has no such key.
func child(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value == key {
			return mapping.Content[index+1]
		}
	}
	return nil
}

// put sets key in a mapping to value, in its place if the mapping says
// the key, and at the end if not.
func put(mapping *yaml.Node, key string, value *yaml.Node) {
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value == key {
			mapping.Content[index+1] = value
			return
		}
	}
	var name yaml.Node
	name.SetString(key)
	mapping.Content = append(mapping.Content, &name, value)
}
