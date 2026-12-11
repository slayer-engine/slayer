package door

import (
	"context"
	"os"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
	"go.uber.org/mock/gomock"
)

// TestTheEnvAsksScroogeOnceAndHandsTheReaderToItsSessions: NewEnv reads
// scrooge from the reader it was given, once, and the stamp the door opens
// sessions with carries the answer and the reader.
func TestTheEnvAsksScroogeOnceAndHandsTheReaderToItsSessions(t *testing.T) {
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_SCROOGE").Return("1", nil)
	env := envAt(t, Given{Context: context.Background(), Now: noon,
		Directory: t.TempDir(), Settings: reader})
	stamp := env.build.hillside()
	if !stamp.Scrooge() || stamp.Settings() != reader {
		t.Errorf("the stamp has scrooge %v and settings %v", stamp.Scrooge(),
			stamp.Settings())
	}
}

// anti-test: an env given no settings asks no scrooge, and one given
// settings that refuse is not made.
func TestAnEnvWithNoSettingsAsksNoScroogeAndARefusalStopsIt(t *testing.T) {
	env := envAt(t, Given{Context: context.Background(), Now: noon,
		Directory: t.TempDir()})
	if env.build.hillside().Scrooge() || env.build.hillside().Settings() != nil {
		t.Error("an env with no settings asks for scrooge")
	}
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_SCROOGE").Return("", os.ErrInvalid)
	_, err := NewEnv(Given{Context: context.Background(), Now: noon,
		Directory: t.TempDir(), Settings: reader,
		Environment: func(string) (string, bool) { return "", false }})
	if err == nil {
		t.Error("an env was made from settings that refuse")
	}
}
