package dispatch

import (
	"encoding/json"
	"slices"
)

// The names a scene file gives its front camera's place and aim.
const (
	frontCameraName = "front"
	locationSection = "location"
	orientationName = "orientation"
	atField         = "at"
	lookAtField     = "look_at"
)

// expectedEdit is the fields of an expected edit that say what kind of
// change it is: film fields, and the camera's place and aim.
type expectedEdit struct {
	Width  *float64  `json:"width"`
	Height *float64  `json:"height"`
	Rays   *float64  `json:"rays"`
	At     []float64 `json:"at"`
	LookAt []float64 `json:"look_at"`
}

// expectedKinds is the kinds of change the case's expected edit makes,
// against the scene's front camera: object-move for an object action;
// film for a width, height or rays; camera for a place or aim that is
// not the scene's. A case that carries no expected edit has none.
func (one Case) expectedKinds(scene Scene) []Kind {
	if len(one.Action) > nothing {
		return []Kind{KindObjectMove}
	}
	var edit expectedEdit
	if len(one.Expected) == nothing ||
		json.Unmarshal(one.Expected, &edit) != nil {
		return nil
	}
	var kinds []Kind
	if edit.Width != nil || edit.Height != nil || edit.Rays != nil {
		kinds = append(kinds, KindFilm)
	}
	if moved(edit.At, scene.At) || moved(edit.LookAt, scene.LookAt) {
		kinds = append(kinds, KindCamera)
	}
	return kinds
}

// moved is whether an edit gives a point other than the one the scene
// has. An edit that gives none has not moved it.
func moved(edit, scene []float64) bool {
	return len(edit) > nothing && !slices.Equal(edit, scene)
}

// frontCamera is the place and aim of the front camera in a scene's
// cameras section, or nothing for what the section does not give.
func frontCamera(cameras any) (at, lookAt []float64) {
	front := section(section(cameras, frontCameraName), locationSection)
	aim := section(section(cameras, frontCameraName), orientationName)
	return numbers(front[atField]), numbers(aim[lookAtField])
}

// section is a value's part under a key, if the value is a map.
func section(value any, key string) map[string]any {
	entries, _ := value.(map[string]any)
	inner, _ := entries[key].(map[string]any)
	return inner
}

// numbers is a list of numbers read from a scene file, as the reader
// of the file gave it: whole numbers or fractions.
func numbers(value any) []float64 {
	list, _ := value.([]any)
	var read []float64
	for _, each := range list {
		switch number := each.(type) {
		case int:
			read = append(read, float64(number))
		case float64:
			read = append(read, number)
		}
	}
	return read
}
