package dispatch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/janearc/puzzlemouth/yamlfile"
)

// The sections of a scene file that name objects: the world's sections,
// and the assets of its set.
const (
	setSection    = "set"
	assetsSection = "assets"
	nameField     = "name"
)

// Case is one request to measure. Only these fields are read; a cases
// file may hold others, such as the expected edit, which are ignored.
type Case struct {
	// ID names the case in the report.
	ID string `json:"id"`
	// Request is the words a person said.
	Request string `json:"request"`
	// Previous is the request before it in the session, if any.
	Previous string `json:"previous"`
	// Scene is the case's own scene, in the shape of a scene file. When
	// absent the scene given for the whole run is used.
	Scene json.RawMessage `json:"scene"`
	// Objects is the object catalogue the resolver is given: identifier
	// to label.
	Objects map[string]CaseObject `json:"objects"`
	// Messages are a chat, as the object-edit cases hold their request:
	// the first message from the user is the request when Request is
	// empty.
	Messages []CaseMessage `json:"messages"`
	// Expected is the edit the case should produce, when it carries one:
	// film fields, camera fields, or a whole scene.
	Expected json.RawMessage `json:"expected"`
	// Action is the object move the case should produce, when it has
	// one.
	Action json.RawMessage `json:"action"`
}

// CaseMessage is one message of a case's chat.
type CaseMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// userRole is the role of the message that holds the request.
const userRole = "user"

// words is what a person said: the request, or else the first message
// from the user.
func (one Case) words() string {
	if one.Request != "" {
		return one.Request
	}
	for _, message := range one.Messages {
		if message.Role == userRole {
			return message.Content
		}
	}
	return ""
}

// CaseObject is one entry of a case's object catalogue.
type CaseObject struct {
	Label string `json:"label"`
}

// sceneFile is the part of a scene file the dispatcher reads: the objects
// of the world and of the set's assets. Every other part is left alone.
type sceneFile struct {
	Scene struct {
		Name    string         `yaml:"name" json:"name"`
		Film    any            `yaml:"film" json:"film"`
		Cameras any            `yaml:"cameras" json:"cameras"`
		World   map[string]any `yaml:"world" json:"world"`
		Set     map[string]any `yaml:"set" json:"set"`
	} `yaml:"scene" json:"scene"`
}

// SceneFromYAML is the objects of a scene file, read through yamlfile.
// name is the file's name for refusals.
func (words Words) SceneFromYAML(name string, raw []byte) (Scene, error) {
	var file sceneFile
	if err := yamlfile.Read(name, raw, &file); err != nil {
		return Scene{}, err
	}
	return words.sceneOfFile(file), nil
}

// sceneOfFile is the objects and front camera of a scene file.
func (words Words) sceneOfFile(file sceneFile) Scene {
	at, lookAt := frontCamera(file.Scene.Cameras)
	return Scene{Objects: words.sceneObjects(file), At: at,
		LookAt: lookAt}
}

// sceneObjects are the objects of a scene file, in name order: each
// entry of each world section but the skipped ones, then each asset of
// the set that has a name.
func (words Words) sceneObjects(file sceneFile) []Object {
	var objects []Object
	for _, section := range sortedKeys(file.Scene.World) {
		entries, isMap := file.Scene.World[section].(map[string]any)
		if !isMap || slices.Contains(words.Skip, section) {
			continue
		}
		for _, name := range sortedKeys(entries) {
			objects = append(objects, Object{Name: name})
		}
	}
	assets, _ := file.Scene.Set[assetsSection].(map[string]any)
	for _, key := range sortedKeys(assets) {
		entry, _ := assets[key].(map[string]any)
		if name, isText := entry[nameField].(string); isText {
			objects = append(objects, Object{ID: key, Name: name})
		}
	}
	return objects
}

// sortedKeys is a map's keys in order, so a run is the same each time.
func sortedKeys(entries map[string]any) []string {
	keys := make([]string, nothing, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// ReadCases is the cases in a file's text: a JSON array of them, or one
// JSON object to a line. A file that is neither is refused with its name.
func ReadCases(name string, raw []byte) ([]Case, error) {
	var cases []Case
	trimmed := bytes.TrimSpace(raw)
	if bytes.HasPrefix(trimmed, []byte("[")) {
		if err := json.Unmarshal(trimmed, &cases); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return cases, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	for {
		var one Case
		err := decoder.Decode(&one)
		if errors.Is(err, io.EOF) {
			return cases, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		cases = append(cases, one)
	}
}

// sceneOf is the scene a case is measured against: its own scene when it
// has one, else the run's; and the catalogue's objects first.
func (words Words) sceneOf(one Case, run Scene) (Scene, error) {
	scene := run
	if len(one.Scene) > nothing {
		var file sceneFile
		if err := json.Unmarshal(one.Scene, &file); err != nil {
			return Scene{}, fmt.Errorf("case %s: scene: %w", one.ID, err)
		}
		scene = words.sceneOfFile(file)
	}
	var catalogue []Object
	seen := map[string]bool{}
	for _, id := range sortedKeysOf(one.Objects) {
		label := one.Objects[id].Label
		catalogue = append(catalogue, Object{ID: id, Name: label})
		seen[strings.ToLower(label)] = true
	}
	for _, object := range scene.Objects {
		if !seen[strings.ToLower(object.Name)] {
			catalogue = append(catalogue, object)
		}
	}
	return Scene{Objects: catalogue, At: scene.At,
		LookAt: scene.LookAt}, nil
}

// sortedKeysOf is a catalogue's identifiers in order.
func sortedKeysOf(catalogue map[string]CaseObject) []string {
	keys := make([]string, nothing, len(catalogue))
	for key := range catalogue {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
