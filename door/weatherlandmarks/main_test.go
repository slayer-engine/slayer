package weatherlandmarks

import (
	"os"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
)

// TestMain keeps every test here off the real settings file.
func TestMain(m *testing.M) { os.Exit(configtest.Isolate(m)) }
