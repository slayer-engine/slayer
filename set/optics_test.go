package set_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/set"
)

func TestNamedCameraOpticsRefuseAmbiguousOrUnsupportedModels(t *testing.T) {
	const schema = "$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json\n"
	for _, each := range []struct{ schema, optics, extra, refusal string }{
		{"", "{projection: rectilinear, gauge: imax, focal_mm: 55}", "", "schema version 2"},
		{schema, "{projection: rectilinear, gauge: imax, focal_mm: 55}", "      wide: 30\n", "both specify field of view"},
		{schema, "{projection: orthographic, gauge: imax, focal_mm: 55}", "", "equidistant"},
		{schema, "{projection: rectilinear, gauge: unknown, focal_mm: 55}", "", "no gauge is called"},
		{schema, "{projection: equidistant, gauge: imax, focal_mm: 1}", "", "gate diagonal"},
	} {
		t.Run(each.refusal, func(t *testing.T) {
			raw := each.schema + fmt.Sprintf(lensSet, "      optics: "+each.optics+"\n"+each.extra)
			raw = strings.Replace(raw, "  cameras:", "  film: {width: 100, height: 75}\n  cameras:", 1)
			if _, err := set.Read("lens.yaml", []byte(raw)); err == nil || !strings.Contains(err.Error(), each.refusal) {
				t.Errorf("got %v, want %q", err, each.refusal)
			}
		})
	}
}
