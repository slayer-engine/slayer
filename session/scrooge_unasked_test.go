package session

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// TestTheZeroStampAsksNoScrooge: a Stamp that was never given settings
// asks for no scrooge, whatever the environment the run was started in.
func TestTheZeroStampAsksNoScrooge(t *testing.T) {
	if (Stamp{}).Scrooge() || (Stamp{}).Settings() != nil {
		t.Error("the zero Stamp asks for scrooge or holds settings")
	}
}

// TestAStampReadingTheSettingsAsksScroogeWhenTheyDo is the anti-test of
// the one above: the reader saying 1 asks, and the Stamp keeps the reader.
func TestAStampReadingTheSettingsAsksScroogeWhenTheyDo(t *testing.T) {
	for said, want := range map[string]bool{"1": true, "0": false, "": false} {
		reader := mocks.NewMockReader(gomock.NewController(t))
		reader.EXPECT().Lookup("SLAYER_SCROOGE").Return(said, nil)
		stamp, err := Stamped("", "", "", "").Reading(reader)
		if err != nil || stamp.Scrooge() != want || stamp.Settings() != reader {
			t.Errorf("%q gave %v, %v; want %v", said, stamp.Scrooge(), err,
				want)
		}
	}
}

// TestAStampRefusesSettingsThatRefuse: a reader that refuses is an
// error, never a stamp that asks no scrooge.
func TestAStampRefusesSettingsThatRefuse(t *testing.T) {
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_SCROOGE").Return("", errors.New("refused"))
	if _, err := Stamped("", "", "", "").Reading(reader); err == nil {
		t.Error("a refusing reader gave a stamp")
	}
}
