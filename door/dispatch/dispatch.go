// Package dispatch picks which local model answers a request. It counts
// what the request asks for, scores the counts, and names the tier whose
// band the score falls in and which may take that kind of action. No
// model is called, and nothing is learned: the same request, scene and
// settings give the same tier every time.
//
// A caller that finds the tier's answer unusable reports the outcome and
// is given the next tier up, or none from the top. The dispatcher never
// goes down. Each decision and each outcome is one JSON line in a log.
//
// The words that decide the kind, the directions and the back-references
// are data, in words.yaml. The tiers are slayer settings, read through
// slayerconfig.
package dispatch

// The counts the package is made of.
const (
	nothing = 0 // defined: none of a thing
	one     = 1 // defined: a single thing, or the step to a next tier
	pair    = 2 // defined: a provider and a model id
)

// everyMatch asks a regular expression for all its matches. Defined.
const everyMatch = -1

// Kind is the sort of action a request asks for.
type Kind string

// The kinds, from the simplest up. A request the word lists cannot place
// is KindUnknown.
const (
	// KindFilm is a change to the film: size, rays, exposure.
	KindFilm Kind = "film"
	// KindCamera is a change to the camera or its aim.
	KindCamera Kind = "camera"
	// KindObjectMove is a move of one object already in the scene.
	KindObjectMove Kind = "object-move"
	// KindCompose is adding something, or composing a scene.
	KindCompose Kind = "compose"
	// KindUnknown is a request none of the word lists place.
	KindUnknown Kind = "unknown"
)

// Kinds is the kinds the word lists decide between, simplest first.
func Kinds() []Kind {
	return []Kind{KindFilm, KindCamera, KindObjectMove, KindCompose}
}

// known is whether a name is one of the kinds the word lists decide
// between.
func known(name string) bool {
	for _, kind := range Kinds() {
		if string(kind) == name {
			return true
		}
	}
	return false
}

// Object is one thing in the scene, by the identifier the resolver uses
// and the name a person says. Either may be empty, not both.
type Object struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Scene is what the dispatcher knows of the scene a request is made
// against: the objects in it, and where its front camera is and looks,
// when it says. The camera is for telling what an edit changed.
type Scene struct {
	Objects []Object  `json:"objects"`
	At      []float64 `json:"at"`
	LookAt  []float64 `json:"look_at"`
}

// Features are the counts taken from a request and its scene.
type Features struct {
	// Kind is the action the request asks for.
	Kind Kind `json:"kind"`
	// Quantities is the numbers and number words in the request.
	Quantities int `json:"quantities"`
	// Directions is the distinct directions named, each counted once.
	Directions int `json:"directions"`
	// Objects is the distinct scene objects the request refers to.
	Objects int `json:"objects"`
	// Back is whether the request refers to an earlier one, and one
	// exists.
	Back bool `json:"back"`
}
