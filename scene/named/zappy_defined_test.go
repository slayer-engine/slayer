package named

import (
	"testing"

	"github.com/slayer-engine/manufactory/bdo/lantern"
)

// zappyForTest is zappy as the assets repository defines it, read
// through the settings file. A settings file that does not name the
// assets, or files that are not there, fail the test with the refusal.
func zappyForTest(t *testing.T) lantern.Design {
	t.Helper()
	defined, err := definedZappy()
	if err != nil {
		t.Fatal(err)
	}
	return defined
}

// nestedForTest is the pair of bands, set from zappy's own axis.
func nestedForTest(t *testing.T) []hoop {
	t.Helper()
	return nested(zappyForTest(t).Axis)
}

// anti-test: the zappy a caller is given is its own copy, channels
// included; changing one changes no other.
func TestDefinedZappyIsACopy(t *testing.T) {
	changed := zappyForTest(t)
	changed.Orbits++
	changed.Channels[0].Name = "changed"
	again := zappyForTest(t)
	if again.Orbits == changed.Orbits ||
		again.Channels[0].Name == "changed" {
		t.Error("changing one zappy changed the next")
	}
}
