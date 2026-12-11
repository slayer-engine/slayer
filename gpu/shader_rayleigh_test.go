package gpu

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/scatter/rayleigh"
)

// floatShare is how near the kernel's float, printed to nine digits, must
// be to the Go constant: a single float's own rounding.
const floatShare = 1e-8 // defined: nine digits are a float's whole width

// shaderPhase is the kernel's gas_phase, as the source says it. The
// kernel cannot import Go, so its Rayleigh constant is handed it in the
// header numbers writes, and this reads both.
func shaderPhase(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile("trace.metal")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	start := strings.Index(text,
		"static float gas_phase(float asymmetry, float cosine) {")
	if start < 0 {
		t.Fatal("trace.metal has no gas_phase")
	}
	end := strings.Index(text[start:], "\n}\n")
	if end < 0 {
		t.Fatal("gas_phase has no end")
	}
	return text[start : start+end]
}

// The constant the kernel is given as gas_rayleigh is the Go package's.
func TestShaderRayleighConstantIsGos(t *testing.T) {
	header := numbers(1, 1)
	found := regexp.MustCompile(
		`gas_rayleigh = ([0-9.eE+-]+);`).FindStringSubmatch(header)
	if found == nil {
		t.Fatal("the header does not give gas_rayleigh")
	}
	given, err := strconv.ParseFloat(found[1], 64)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(given-rayleigh.Lobe) > floatShare*rayleigh.Lobe {
		t.Errorf("kernel's gas_rayleigh %v, Go's rayleigh.Lobe %v",
			given, rayleigh.Lobe)
	}
}

// The kernel's Rayleigh branch is the given constant times one plus the
// cosine squared, as the Go phase is.
func TestShaderRayleighPhaseUsesTheGivenConstant(t *testing.T) {
	body := shaderPhase(t)
	if !strings.Contains(body,
		"gas_rayleigh * (beam_one + cosine * cosine)") {
		t.Errorf("gas_phase's Rayleigh branch is not the Go phase:\n%s",
			body)
	}
}

// The anti-test: the kernel holds no Rayleigh number of its own that could
// drift from Go's. A literal in gas_phase would be one.
func TestShaderHoldsNoRayleighLiteral(t *testing.T) {
	body := shaderPhase(t)
	for _, own := range []string{"0.0596", "0.05968", "0.75", "16 * M_PI",
		"3.0 / 16", "3 / 16"} {
		if strings.Contains(body, own) {
			t.Errorf("gas_phase holds its own number %q", own)
		}
	}
}
