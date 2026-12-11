package scenecomplexity

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
	"go.uber.org/mock/gomock"
)

// TestTheRequestsSettingsReachTheSessionsStamp: the reader in the request
// is asked about scrooge once, and the stamp the sessions are opened with
// carries the answer and the reader.
func TestTheRequestsSettingsReachTheSessionsStamp(t *testing.T) {
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_SCROOGE").Return("1", nil)
	stamp, err := sessionStamp(Request{Settings: reader})
	if err != nil || !stamp.Scrooge() || stamp.Settings() != reader {
		t.Errorf("stamp has scrooge %v, settings %v, err %v",
			stamp.Scrooge(), stamp.Settings(), err)
	}
}

// anti-test: a request with no settings asks none, and settings that
// refuse are an error.
func TestARequestWithNoSettingsAsksNoScroogeAndARefusalIsAnError(t *testing.T) {
	stamp, err := sessionStamp(Request{})
	if err != nil || stamp.Scrooge() || stamp.Settings() != nil {
		t.Errorf("an empty request gave scrooge %v, %v", stamp.Scrooge(), err)
	}
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_SCROOGE").Return("", errors.New("refused"))
	if _, err := sessionStamp(Request{Settings: reader}); err == nil {
		t.Error("settings that refuse gave a stamp")
	}
}
