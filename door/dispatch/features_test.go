package dispatch

import "testing"

// ballAndBox is a scene of two objects: one by name only, one by
// identifier and name.
var ballAndBox = Scene{Objects: []Object{
	{Name: "ball"}, {ID: "O1", Name: "the red box"}}}

// counted is the features of a request on the shipped word lists.
func counted(t *testing.T, request string, scene Scene,
	previous string) Features {
	t.Helper()
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	return words.Count(request, scene, previous)
}

func TestTheKindIsTheListWithMostWordsFound(t *testing.T) {
	cases := map[string]Kind{
		"Make a 100 by 80 picture with two rays.":       KindFilm,
		"Move the front camera east and aim at it.":     KindCamera,
		"Nudge the box to the left as seen in the shot": KindObjectMove,
		"Add a lamp and create a floor.":                KindCompose,
		"Hello there.":                                  KindUnknown,
	}
	for request, want := range cases {
		if got := counted(t, request, Scene{}, "").Kind; got != want {
			t.Errorf("%q is %s, not %s", request, got, want)
		}
	}
}

func TestATieInKindGoesToTheMoreComplex(t *testing.T) {
	got := counted(t, "Move the camera.", Scene{}, "").Kind
	if got != KindObjectMove {
		t.Errorf("one camera word and one move word gave %s", got)
	}
}

func TestACameraWordInAMoveStaysAMove(t *testing.T) {
	request := "Nudge the red box 2 m to the left as seen by the camera."
	if got := counted(t, request, ballAndBox, "").Kind; got != KindObjectMove {
		t.Errorf("a move that mentions the camera is %s", got)
	}
}

func TestQuantitiesAreDigitsAndNumberWords(t *testing.T) {
	cases := map[string]int{
		"Move it two metres.":                      1,
		"Make it 96 by 144 with three rays.":       3,
		"Move 0.75 metres and half a metre":        2,
		"Set the camera at [0,-8,2].":              3,
		"Nothing to count here.":                   0,
		"Add one lamp. Add one more. Add one last": 3,
	}
	for request, want := range cases {
		if got := counted(t, request, Scene{}, "").Quantities; got != want {
			t.Errorf("%q has %d quantities, not %d", request, got, want)
		}
	}
}

func TestADirectionNamedTwiceIsCountedOnce(t *testing.T) {
	cases := map[string]int{
		"Move it east, then east again.":          1,
		"Move it up and higher and above.":        1,
		"Move it east and up.":                    2,
		"Move it east, up, left and south.":       4,
		"Move it somewhere":                       0,
		"Put the camera lower, below, and east.":  2,
		"Slide it left and then right and left.":  2,
		"Raise it, then move it upward and down.": 2,
	}
	for request, want := range cases {
		if got := counted(t, request, Scene{}, "").Directions; got != want {
			t.Errorf("%q names %d directions, not %d", request, got, want)
		}
	}
}

func TestObjectsAreFoundByNameAndByIdentifier(t *testing.T) {
	cases := map[string]int{
		"Move the ball.":                   1,
		"Move the red box.":                1,
		"Move red box.":                    1,
		"Move O1 and the ball.":            2,
		"Move O1 and the red box.":         1,
		"Move the ball and ball again.":    1,
		"Move the blue sphere.":            0,
		"Move the redbox.":                 0,
		"Move the ball's red box.":         2,
		"Move the red.":                    0,
		"Where is the ball? Move o1 twice": 2,
	}
	for request, want := range cases {
		got := counted(t, request, ballAndBox, "").Objects
		if got != want {
			t.Errorf("%q refers to %d objects, not %d", request, got, want)
		}
	}
}

func TestABackReferenceNeedsAnEarlierRequest(t *testing.T) {
	request := "Do that again."
	if !counted(t, request, Scene{}, "Move the ball.").Back {
		t.Error("a back-reference after an earlier request was missed")
	}
	if counted(t, request, Scene{}, "").Back {
		t.Error("a back-reference was counted with no earlier request")
	}
	if counted(t, "Move the ball.", Scene{}, "Move it.").Back {
		t.Error("a request with no back-word was a back-reference")
	}
	if !counted(t, "Go once more.", Scene{}, "Go.").Back {
		t.Error("a phrase in the back list was missed")
	}
}

// weighted is the default word lists with the weights given.
func weighted(t *testing.T, weights map[string]int) Words {
	t.Helper()
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	words.Weights = weights
	return words
}

func TestScoreAddsTheFeaturesByTheWeightsGiven(t *testing.T) {
	words := weighted(t, map[string]int{"object-move": 10, "quantity": 100,
		"direction": 1000, "object": 10000, "back": 100000})
	features := Features{Kind: KindObjectMove, Quantities: 2,
		Directions: 1, Objects: 1, Back: true}
	if got := words.Score(features); got != 111210 {
		t.Errorf("score %d, not 111210", got)
	}
	features.Back = false
	if got := words.Score(features); got != 11210 {
		t.Errorf("without the back-reference the score is %d", got)
	}
}

func TestMoreIsAskedMoreScores(t *testing.T) {
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	small := words.Score(Features{Kind: KindCamera})
	large := words.Score(Features{Kind: KindCompose, Quantities: 3,
		Directions: 2, Objects: 2})
	if large <= small {
		t.Errorf("a heavier request scored %d, a lighter one %d", large,
			small)
	}
}
