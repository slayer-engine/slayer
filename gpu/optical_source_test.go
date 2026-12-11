//go:build darwin

package gpu

import (
	"strings"
	"testing"
)

func TestOpticalShaderUsesSeparateOptInBindings(t *testing.T) {
	legacy := sourceWith(0, probeVolumes)
	if strings.Contains(legacy, "OpticalInitialState") ||
		strings.Contains(legacy, "clear_media") ||
		strings.Contains(legacy, "struct ClearMedium {") ||
		strings.Contains(legacy, "SLAYER_OPTICAL_MEDIA") {
		t.Fatal("legacy shader source contains optical state")
	}
	optical := sourceWithOpticalState(0, probeVolumes)
	for _, want := range []string{
		"#define SLAYER_OPTICAL_MEDIA 1",
		"struct ClearMedium {",
		"constant OpticalInitialState *initial_media [[buffer(18)]]",
		"device float *out [[buffer(19)]]",
		"device const ClearMedium *clear_media [[buffer(17)]]",
		"active.medium",
	} {
		if !strings.Contains(optical, want) {
			t.Errorf("optical shader source lacks %q", want)
		}
	}
}
