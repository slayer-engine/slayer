package door

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	doorbench "github.com/slayer-engine/slayer/door/bench"
	benchmocks "github.com/slayer-engine/slayer/door/bench/mocks"
	"go.uber.org/mock/gomock"
)

// benchCheckoutWithRunner creates a temporary built checkout root and
// returns a doorbench.Checkout wired to a generated MockRunner.
func benchCheckoutWithRunner(t *testing.T) (*doorbench.Checkout,
	*benchmocks.MockRunner, string) {
	t.Helper()
	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "slayer"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	mock := benchmocks.NewMockRunner(gomock.NewController(t))
	checkout, err := doorbench.NewCheckout(root, mock)
	if err != nil {
		t.Fatal(err)
	}
	return checkout, mock, root
}

// slayerSubcommand strips the binary prefix (or "game lane gpu -- <bin>")
// from a bench argv slice, returning the flags passed to door.Tool.
func slayerSubcommand(t *testing.T, argv []string) []string {
	t.Helper()
	for i, word := range argv {
		if word == "assess" || word == "draw" {
			return argv[i:]
		}
	}
	t.Fatalf("argv %v contains neither assess nor draw", argv)
	return nil
}

// TestBenchContractArgvMatchesDoorDeclarations
//
//	tests: Tool, doorbench.Checkout.Assess, doorbench.Checkout.AssessFrom, doorbench.Checkout.Draw
//	behaviour: assess, assess --source-path and draw argv from bench.Checkout parse cleanly in door.Tool
//	added: 2026-12-11
func TestBenchContractArgvMatchesDoorDeclarations(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "missing-config"))
	checkout, mock, root := benchCheckoutWithRunner(t)
	setPath := ball(t)
	outPNG := filepath.Join(t.TempDir(), "preview.png")
	size, err := doorbench.NewSize(64, 64, 1)
	if err != nil {
		t.Fatal(err)
	}

	var assessArgs, assessFromArgs, drawArgs []string
	mock.EXPECT().Run(gomock.Any(), root, gomock.Any()).DoAndReturn(
		func(_ context.Context, _ string, argv []string) ([]byte, error) {
			assessArgs = append([]string(nil), argv...)
			return nil, nil
		})
	mock.EXPECT().Run(gomock.Any(), root, gomock.Any()).DoAndReturn(
		func(_ context.Context, _ string, argv []string) ([]byte, error) {
			assessFromArgs = append([]string(nil), argv...)
			return nil, nil
		})
	mock.EXPECT().Run(gomock.Any(), root, gomock.Any()).DoAndReturn(
		func(_ context.Context, _ string, argv []string) ([]byte, error) {
			drawArgs = append([]string(nil), argv...)
			return nil, nil
		})

	ctx := context.Background()
	if err := checkout.Assess(ctx, setPath); err != nil {
		t.Fatal(err)
	}
	if err := checkout.AssessFrom(ctx, setPath, filepath.Join(t.TempDir(), "authored.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := checkout.Draw(ctx, setPath, outPNG, size); err != nil {
		t.Fatal(err)
	}

	env := envIn(t, ctx, t.TempDir())
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"assess", slayerSubcommand(t, assessArgs)},
		{"assess-from", slayerSubcommand(t, assessFromArgs)},
		{"draw-dry-run", append(slayerSubcommand(t, drawArgs), "--dry-run")},
	} {
		got := running(Tool(env), tc.args...)
		if got.code != 0 {
			t.Errorf("%s (%v) failed with code %d: %q",
				tc.name, tc.args, got.code, got.wrongSaid)
		}
	}
}

// TestBenchContractInvalidSetIsRefusedByDoor
//
//	tests: Tool, doorbench.Checkout.Assess
//	behaviour: bench.Checkout.Assess argv for an invalid set file is refused by door.Tool
//	anti-test of: TestBenchContractArgvMatchesDoorDeclarations
//	added: 2026-12-11
func TestBenchContractInvalidSetIsRefusedByDoor(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "missing-config"))
	checkout, mock, root := benchCheckoutWithRunner(t)
	badSet := written(t, t.TempDir(), "invalid.yaml", "scene:\n  unknown-key: 1\n")

	var assessArgs []string
	mock.EXPECT().Run(gomock.Any(), root, gomock.Any()).DoAndReturn(
		func(_ context.Context, _ string, argv []string) ([]byte, error) {
			assessArgs = append([]string(nil), argv...)
			return nil, nil
		})
	if err := checkout.Assess(context.Background(), badSet); err != nil {
		t.Fatal(err)
	}

	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), slayerSubcommand(t, assessArgs)...)
	if got.code == 0 || !strings.Contains(got.wrongSaid, "will not draw") {
		t.Fatalf("assess argv for invalid set gave code %d (%q), want refusal",
			got.code, got.wrongSaid)
	}
}
