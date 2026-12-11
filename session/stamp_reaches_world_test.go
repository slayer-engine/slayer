package session

import (
	"errors"
	"io"
	"testing"

	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/slayerconfig/mocks"
	"go.uber.org/mock/gomock"
)

// stampOf is a Stamp that has read a mock reader saying scrooge is asked,
// and the reader itself.
func stampOf(t *testing.T) (Stamp, *mocks.MockReader) {
	t.Helper()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_SCROOGE").Return("1", nil)
	stamp, err := Stamped("", "", "", "").Reading(reader)
	if err != nil {
		t.Fatal(err)
	}
	return stamp, reader
}

// TestTheSettingsOfAStampReachTheWorldWhereAFrameIsPlaced: what a run's
// stamp asked is on the world a frame is drawn from.
func TestTheSettingsOfAStampReachTheWorldWhereAFrameIsPlaced(t *testing.T) {
	stamp, reader := stampOf(t)
	given := asked{scrooge: stamp.scrooge, settings: stamp.settings}
	world := thing.NewWorld()
	given.placing(world)
	if !world.Scrooge || world.Settings != reader {
		t.Errorf("world has scrooge %v and settings %v", world.Scrooge,
			world.Settings)
	}
	bare := thing.NewWorld()
	asked{}.placing(bare)
	if bare.Scrooge || bare.Settings != nil {
		t.Error("a request given no settings put some on the world")
	}
}

// TestTheSequenceVerbHandsItsStampToTheFramesItDraws: the stamp the
// sequence verb was given is on the request its frames are staged from.
func TestTheSequenceVerbHandsItsStampToTheFramesItDraws(t *testing.T) {
	stamp, reader := stampOf(t)
	stopped := errors.New("stopped after staging was asked")
	var seen asked
	err := drawPreparedSequence(sequencePlan{stamp: stamp}, nil, false,
		io.Discard, sequencePreparation{
			request: func(string) (asked, error) { return asked{}, nil },
			stage: func(given asked) (*thing.World, tally, asked, error) {
				seen = given
				return nil, tally{}, given, stopped
			}})
	if !errors.Is(err, stopped) || !seen.scrooge || seen.settings != reader {
		t.Errorf("staging was asked with scrooge %v, settings %v, err %v",
			seen.scrooge, seen.settings, err)
	}
}
