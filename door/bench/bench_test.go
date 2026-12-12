package bench_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
	"pgregory.net/rapid"

	"github.com/slayer-engine/slayer/door/bench"
	"github.com/slayer-engine/slayer/door/bench/mocks"
)

const (
	// directoryMode is the mode of the directories tests make.
	directoryMode = 0o755

	// binaryMode is the mode of the files tests make.
	binaryMode = 0o755

	// prefix opens every refusal.
	prefix = "door/bench: "

	// lowestPixels and the three after it are the bounds of a preview
	// size.
	lowestPixels  = 16
	highestPixels = 4096
	lowestRays    = 1
	highestRays   = 16

	// longestTail is the most bytes of a failed run's output carried in
	// a refusal.
	longestTail = 600

	// axisCount is how many numbers a size holds: width, height, rays.
	axisCount = 3

	// raysAxis is the place of the rays among a size's numbers.
	raysAxis = 2

	// farBeyond is how far past a bound the generators reach.
	farBeyond = 900
)

// words gives its arguments as a list.
func words(given ...string) []string {
	return given
}

// sizes gives its arguments as a list.
func sizes(given ...*bench.Size) []*bench.Size {
	return given
}

// bytesOf gives the bytes of text.
func bytesOf(text string) []byte {
	return []byte(text)
}

// builtRoot makes a checkout that has an empty bin/slayer in it.
func builtRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), directoryMode); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(root, "bin", "slayer")
	if err := os.WriteFile(empty, nil, binaryMode); err != nil {
		t.Fatal(err)
	}
	return root
}

// newBench makes a Checkout over a built checkout and a mock Runner, and
// gives them with the checkout's root.
func newBench(t *testing.T) (*bench.Checkout, *mocks.MockRunner, string) {
	t.Helper()
	mock := mocks.NewMockRunner(gomock.NewController(t))
	root := builtRoot(t)
	checkout, err := bench.NewCheckout(root, mock)
	if err != nil {
		t.Fatal(err)
	}
	return checkout, mock, root
}

// sizeOf makes a size that must be valid.
func sizeOf(t *testing.T, width, height, rays int) *bench.Size {
	t.Helper()
	size, err := bench.NewSize(width, height, rays)
	if err != nil {
		t.Fatal(err)
	}
	return size
}

// requireRefusal fails the test unless err is a door/bench refusal.
func requireRefusal(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("want a refusal, got nil")
	}
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Fatalf("refusal %q does not open with %q", err, prefix)
	}
}

// longOutput is output far longer than the tail, with its two ends
// marked.
func longOutput() []byte {
	return bytesOf("HEAD" + strings.Repeat("x", 2*longestTail) + "TAIL")
}

// printedBoth says whether out holds the words out and err.
func printedBoth(out []byte) bool {
	return strings.Contains(string(out), "out") &&
		strings.Contains(string(out), "err")
}

// TestExecRunnerZeroExit
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: a command that exits zero gives no error and its output
//	added: 2026-12-11
func TestExecRunnerZeroExit(t *testing.T) {
	ctx := context.Background()
	out, err := bench.NewExecRunner().Run(ctx, t.TempDir(), words("true"))
	if err != nil || len(out) != 0 {
		t.Fatalf("true gave %q, %v", out, err)
	}
}

// TestExecRunnerNonZeroExit
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: a command that exits other than zero is an exit error
//	anti-test of: TestExecRunnerZeroExit
//	added: 2026-12-11
func TestExecRunnerNonZeroExit(t *testing.T) {
	ctx := context.Background()
	out, err := bench.NewExecRunner().Run(ctx, t.TempDir(), words("false"))
	var exited *exec.ExitError
	if !errors.As(err, &exited) {
		t.Fatalf("false gave %v, want an exit error", err)
	}
	if len(out) != 0 {
		t.Fatalf("false printed %q", out)
	}
}

// TestExecRunnerBothStreams
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: standard output and standard error come back together
//	added: 2026-12-11
func TestExecRunnerBothStreams(t *testing.T) {
	script := words("sh", "-c", "echo out; echo err >&2")
	out, err := bench.NewExecRunner().Run(context.Background(), t.TempDir(), script)
	if err != nil {
		t.Fatal(err)
	}
	if !printedBoth(out) {
		t.Fatalf("output %q lacks one stream", out)
	}
}

// TestExecRunnerFailureKeepsOutput
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: a script that exits 3 is an error and still gives its output
//	anti-test of: TestExecRunnerBothStreams
//	added: 2026-12-11
func TestExecRunnerFailureKeepsOutput(t *testing.T) {
	script := words("sh", "-c", "echo out; echo err >&2; exit 3")
	out, err := bench.NewExecRunner().Run(context.Background(), t.TempDir(), script)
	if err == nil {
		t.Fatal("want an error from exit 3")
	}
	if !printedBoth(out) {
		t.Fatalf("output %q lost on failure", out)
	}
}

// TestExecRunnerCancelled
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: a context already cancelled starts nothing and says so
//	added: 2026-12-11
func TestExecRunnerCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := bench.NewExecRunner().Run(ctx, t.TempDir(), words("true"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context gave %v", err)
	}
}

// TestExecRunnerLiveContext
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: the same command under a live context runs without error
//	anti-test of: TestExecRunnerCancelled
//	added: 2026-12-11
func TestExecRunnerLiveContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := bench.NewExecRunner().Run(ctx, t.TempDir(), words("true")); err != nil {
		t.Fatal(err)
	}
}

// printedDirectory runs pwd in directory and gives where it says it is.
func printedDirectory(t *testing.T, directory string) string {
	t.Helper()
	out, err := bench.NewExecRunner().Run(context.Background(), directory, words("pwd"))
	if err != nil {
		t.Fatal(err)
	}
	printed, err := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	return printed
}

// TestExecRunnerDirectory
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: the command runs in the directory it was given
//	added: 2026-12-11
func TestExecRunnerDirectory(t *testing.T) {
	first := t.TempDir()
	want, err := filepath.EvalSymlinks(first)
	if err != nil {
		t.Fatal(err)
	}
	if got := printedDirectory(t, first); got != want {
		t.Fatalf("ran in %q, want %q", got, want)
	}
}

// TestExecRunnerOtherDirectoryPrintsOtherPlace
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: a different directory given makes the command print a different place
//	anti-test of: TestExecRunnerDirectory
//	added: 2026-12-11
func TestExecRunnerOtherDirectoryPrintsOtherPlace(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	if printedDirectory(t, first) == printedDirectory(t, second) {
		t.Fatal("two directories printed the same place")
	}
}

// TestExecRunnerNoCommand
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: an empty argv is refused and nothing is printed
//	added: 2026-12-11
func TestExecRunnerNoCommand(t *testing.T) {
	out, err := bench.NewExecRunner().Run(context.Background(), t.TempDir(), nil)
	requireRefusal(t, err)
	if out != nil {
		t.Fatalf("refusal gave output %q", out)
	}
}

// TestExecRunnerLoneWordRuns
//
//	tests: NewExecRunner, execRunner.Run
//	behaviour: an argv of one word runs that command and prints its output
//	anti-test of: TestExecRunnerNoCommand
//	added: 2026-12-11
func TestExecRunnerLoneWordRuns(t *testing.T) {
	directory := t.TempDir()
	out, err := bench.NewExecRunner().Run(context.Background(), directory,
		words("pwd"))
	if err != nil || len(out) == 0 {
		t.Fatalf("pwd gave %q, %v", out, err)
	}
}

// sizeCase is one call of NewSize and whether it is accepted.
type sizeCase struct {
	name                string
	width, height, rays int
	accepted            bool
}

// sizeCases pairs every edge accepted with the step past it refused.
func sizeCases() []sizeCase {
	return []sizeCase{
		{"lowest width", lowestPixels, 64, 1, true},
		{"width one below", lowestPixels - 1, 64, 1, false},
		{"highest width", highestPixels, 64, 1, true},
		{"width one above", highestPixels + 1, 64, 1, false},
		{"lowest height", 64, lowestPixels, 1, true},
		{"height one below", 64, lowestPixels - 1, 1, false},
		{"highest height", 64, highestPixels, 1, true},
		{"height one above", 64, highestPixels + 1, 1, false},
		{"lowest rays", 64, 64, lowestRays, true},
		{"rays one below", 64, 64, lowestRays - 1, false},
		{"highest rays", 64, 64, highestRays, true},
		{"rays one above", 64, 64, highestRays + 1, false},
	}
}

// TestNewSize
//
//	tests: NewSize
//	behaviour: the lowest and highest width, height and rays are each accepted
//	added: 2026-12-11
func TestNewSize(t *testing.T) {
	for _, each := range sizeCases() {
		if !each.accepted {
			continue
		}
		size, err := bench.NewSize(each.width, each.height, each.rays)
		if err != nil || size == nil {
			t.Errorf("%s: refused: %v", each.name, err)
		}
	}
}

// TestNewSizeRefusesOneStepPastEachEdge
//
//	tests: NewSize
//	behaviour: one step past each edge of width, height and rays is refused
//	anti-test of: TestNewSize
//	added: 2026-12-11
func TestNewSizeRefusesOneStepPastEachEdge(t *testing.T) {
	for _, each := range sizeCases() {
		if each.accepted {
			continue
		}
		size, err := bench.NewSize(each.width, each.height, each.rays)
		requireRefusal(t, err)
		if size != nil {
			t.Errorf("%s: refusal gave a size", each.name)
		}
	}
}

// TestSizeDimensionsGiveWidthHeightRays
//
//	tests: Size.Dimensions
//	behaviour: the dimensions are the width, height and rays in that order
//	added: 2026-12-11
func TestSizeDimensionsGiveWidthHeightRays(t *testing.T) {
	width, height, rays := sizeOf(t, 320, 200, 3).Dimensions()
	if width != 320 || height != 200 || rays != 3 {
		t.Fatalf("dimensions %d, %d, %d, want 320, 200, 3", width, height,
			rays)
	}
}

// TestSizeDimensionsFollowTheirPlaces
//
//	tests: Size.Dimensions
//	behaviour: a size with width and height swapped swaps what it gives
//	anti-test of: TestSizeDimensionsGiveWidthHeightRays
//	added: 2026-12-11
func TestSizeDimensionsFollowTheirPlaces(t *testing.T) {
	width, height, rays := sizeOf(t, 200, 320, 3).Dimensions()
	if width != 200 || height != 320 || rays != 3 {
		t.Fatalf("dimensions %d, %d, %d, want 200, 320, 3", width, height,
			rays)
	}
	otherWidth, otherHeight, _ := sizeOf(t, 320, 200, 3).Dimensions()
	if width == otherWidth || height == otherHeight {
		t.Fatal("two sizes gave the same width or height")
	}
}

// TestNewCheckoutBuilt
//
//	tests: NewCheckout
//	behaviour: a checkout with bin/slayer and a runner is taken
//	added: 2026-12-11
func TestNewCheckoutBuilt(t *testing.T) {
	mock := mocks.NewMockRunner(gomock.NewController(t))
	checkout, err := bench.NewCheckout(builtRoot(t), mock)
	if err != nil || checkout == nil {
		t.Fatalf("built checkout refused: %v", err)
	}
}

// TestNewCheckoutNotBuilt
//
//	tests: NewCheckout
//	behaviour: a checkout with no bin/slayer is refused as not built
//	anti-test of: TestNewCheckoutBuilt
//	added: 2026-12-11
func TestNewCheckoutNotBuilt(t *testing.T) {
	mock := mocks.NewMockRunner(gomock.NewController(t))
	checkout, err := bench.NewCheckout(t.TempDir(), mock)
	requireRefusal(t, err)
	if checkout != nil {
		t.Fatal("refusal gave a checkout")
	}
	if !strings.Contains(err.Error(), "not been built") {
		t.Fatalf("refusal %q does not say it is not built", err)
	}
}

// TestNewCheckoutKeepsRootAndRunner
//
//	tests: NewCheckout, Checkout.Assess
//	behaviour: the runner given is the one used, in the root given
//	added: 2026-12-11
func TestNewCheckoutKeepsRootAndRunner(t *testing.T) {
	checkout, mock, root := newBench(t)
	mock.EXPECT().Run(gomock.Any(), root, gomock.Any()).Return(nil, nil).
		Times(1)
	if err := checkout.Assess(context.Background(), "scene.yaml"); err != nil {
		t.Fatal(err)
	}
}

// TestNewCheckoutNoRunner
//
//	tests: NewCheckout
//	behaviour: a built checkout with a nil runner is refused
//	anti-test of: TestNewCheckoutKeepsRootAndRunner
//	added: 2026-12-11
func TestNewCheckoutNoRunner(t *testing.T) {
	checkout, err := bench.NewCheckout(builtRoot(t), nil)
	requireRefusal(t, err)
	if checkout != nil {
		t.Fatal("refusal gave a checkout")
	}
}

// TestAssessRuns
//
//	tests: Checkout.Assess
//	behaviour: assess runs the checkout's binary in the checkout on the set
//	added: 2026-12-11
func TestAssessRuns(t *testing.T) {
	checkout, mock, root := newBench(t)
	binary := filepath.Join(root, "bin", "slayer")
	mock.EXPECT().Run(context.Background(), root,
		words(binary, "assess", "scene.yaml")).Return(bytesOf("ok"), nil)
	if err := checkout.Assess(context.Background(), "scene.yaml"); err != nil {
		t.Fatal(err)
	}
}

// TestAssessFails
//
//	tests: Checkout.Assess
//	behaviour: a failed assess is refused with its cause and the output's end
//	anti-test of: TestAssessRuns
//	added: 2026-12-11
func TestAssessFails(t *testing.T) {
	checkout, mock, _ := newBench(t)
	cause := errors.New("exit status 1")
	mock.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(longOutput(), cause)
	err := checkout.Assess(context.Background(), "scene.yaml")
	requireRefusal(t, err)
	if !errors.Is(err, cause) {
		t.Fatalf("refusal %v does not wrap its cause", err)
	}
	if !strings.HasSuffix(err.Error(), "TAIL") {
		t.Fatalf("refusal does not end with the end of the output")
	}
	if strings.Contains(err.Error(), "HEAD") {
		t.Fatal("refusal carries the start of the output")
	}
}

// TestAssessFromPassesTheAuthoredSourceBesideTheCopy
//
//	tests: Checkout.AssessFrom
//	behaviour: a copy with another authored path gets a --source-path flag
//	added: 2026-12-11
func TestAssessFromPassesTheAuthoredSourceBesideTheCopy(t *testing.T) {
	checkout, mock, root := newBench(t)
	binary := filepath.Join(root, "bin", "slayer")
	ctx := t.Context()
	mock.EXPECT().Run(ctx, root, words(binary, "assess", "working.yaml",
		"--source-path", "authored.yaml")).Return(bytesOf("ok"), nil)
	if err := checkout.AssessFrom(ctx, "working.yaml", "authored.yaml"); err != nil {
		t.Fatal(err)
	}
}

// TestAssessFromSamePathAddsNoSourceFlag
//
//	tests: Checkout.AssessFrom
//	behaviour: an authored path equal to the copy's adds no --source-path
//	anti-test of: TestAssessFromPassesTheAuthoredSourceBesideTheCopy
//	added: 2026-12-11
func TestAssessFromSamePathAddsNoSourceFlag(t *testing.T) {
	checkout, mock, root := newBench(t)
	binary := filepath.Join(root, "bin", "slayer")
	ctx := t.Context()
	mock.EXPECT().Run(ctx, root, words(binary, "assess", "same.yaml")).
		Return(bytesOf("ok"), nil)
	if err := checkout.AssessFrom(ctx, "same.yaml", "same.yaml"); err != nil {
		t.Fatal(err)
	}
}

// TestAssessFailureShortOutput
//
//	tests: Checkout.Assess
//	behaviour: failed output under the limit is carried whole in the refusal
//	added: 2026-12-11
func TestAssessFailureShortOutput(t *testing.T) {
	checkout, mock, _ := newBench(t)
	mock.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(bytesOf("HEAD short TAIL"), errors.New("exit status 1"))
	err := checkout.Assess(context.Background(), "scene.yaml")
	requireRefusal(t, err)
	if !strings.HasSuffix(err.Error(), "HEAD short TAIL") {
		t.Fatalf("refusal %q lost short output", err)
	}
}

// TestAssessFailureLongOutputIsClipped
//
//	tests: Checkout.Assess
//	behaviour: failed output over the limit is carried as exactly its last 600 bytes
//	anti-test of: TestAssessFailureShortOutput
//	added: 2026-12-11
func TestAssessFailureLongOutputIsClipped(t *testing.T) {
	checkout, mock, _ := newBench(t)
	mock.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(longOutput(), errors.New("exit status 1"))
	err := checkout.Assess(context.Background(), "scene.yaml")
	requireRefusal(t, err)
	_, carried, found := strings.Cut(err.Error(), "\n")
	if !found || len(carried) != longestTail {
		t.Fatalf("refusal carried %d bytes, want %d", len(carried),
			longestTail)
	}
}

// TestDrawRuns
//
//	tests: Checkout.Draw
//	behaviour: draw goes through the gpu lane with every flag in its place
//	added: 2026-12-11
func TestDrawRuns(t *testing.T) {
	checkout, mock, root := newBench(t)
	binary := filepath.Join(root, "bin", "slayer")
	want := words("game", "lane", "gpu", "--", binary, "draw", "scene.yaml",
		"--out", "preview.png", "--width", "64", "--height", "48",
		"--rays", "4")
	mock.EXPECT().Run(context.Background(), root, want).Return(nil, nil)
	err := checkout.Draw(context.Background(), "scene.yaml", "preview.png",
		sizeOf(t, 64, 48, 4))
	if err != nil {
		t.Fatal(err)
	}
}

// TestDrawNoSize
//
//	tests: Checkout.Draw
//	behaviour: with no size the draw is refused and nothing is run
//	anti-test of: TestDrawRuns
//	added: 2026-12-11
func TestDrawNoSize(t *testing.T) {
	checkout, _, _ := newBench(t)
	err := checkout.Draw(context.Background(), "a.yaml", "a.png", nil)
	requireRefusal(t, err)
}

// drawnTwice gives the argv that draws at each of two sizes send to
// the runner, from one Checkout.
func drawnTwice(t *testing.T, narrow, wide *bench.Size) ([]string, []string) {
	t.Helper()
	checkout, mock, _ := newBench(t)
	var sent [][]string
	mock.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, _ string, argv []string) ([]byte, error) {
			sent = append(sent, argv)
			return nil, nil
		}).Times(2)
	for _, size := range sizes(narrow, wide) {
		err := checkout.Draw(context.Background(), "a.yaml", "a.png", size)
		if err != nil {
			t.Fatal(err)
		}
	}
	return sent[0], sent[1]
}

// TestDrawSizeReachesArgv
//
//	tests: Checkout.Draw
//	behaviour: changing only the width changes only the width in the argv
//	added: 2026-12-11
func TestDrawSizeReachesArgv(t *testing.T) {
	first, second := drawnTwice(t, sizeOf(t, 64, 48, 4), sizeOf(t, 65, 48, 4))
	if len(first) != len(second) {
		t.Fatalf("argv lengths differ: %v, %v", first, second)
	}
	differ := 0
	for i := range first {
		if first[i] != second[i] {
			differ++
		}
	}
	if differ != 1 {
		t.Fatalf("%d words differ, want 1: %v, %v", differ, first, second)
	}
}

// TestDrawSameSizeSameArgv
//
//	tests: Checkout.Draw
//	behaviour: two draws at one size send the same argv both times
//	anti-test of: TestDrawSizeReachesArgv
//	added: 2026-12-11
func TestDrawSameSizeSameArgv(t *testing.T) {
	first, second := drawnTwice(t, sizeOf(t, 64, 48, 4), sizeOf(t, 64, 48, 4))
	if !slices.Equal(first, second) {
		t.Fatalf("one size gave two argv: %v, %v", first, second)
	}
}

// TestDrawFails
//
//	tests: Checkout.Draw
//	behaviour: a failed draw is refused with its cause and the output's end
//	added: 2026-12-11
func TestDrawFails(t *testing.T) {
	checkout, mock, _ := newBench(t)
	cause := errors.New("exit status 2")
	mock.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(longOutput(), cause)
	err := checkout.Draw(context.Background(), "a.yaml", "a.png",
		sizeOf(t, 64, 48, 4))
	requireRefusal(t, err)
	if !errors.Is(err, cause) || !strings.HasSuffix(err.Error(), "TAIL") {
		t.Fatalf("refusal %v lacks its cause or the end of the output", err)
	}
	if strings.Contains(err.Error(), "HEAD") {
		t.Fatal("refusal carries the start of the output")
	}
}

// TestDrawPrintingWithoutFailureIsNotRefused
//
//	tests: Checkout.Draw
//	behaviour: a draw that prints a lot and exits zero is not refused
//	anti-test of: TestDrawFails
//	added: 2026-12-11
func TestDrawPrintingWithoutFailureIsNotRefused(t *testing.T) {
	checkout, mock, _ := newBench(t)
	mock.EXPECT().Run(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(longOutput(), nil)
	err := checkout.Draw(context.Background(), "a.yaml", "a.png",
		sizeOf(t, 64, 48, 4))
	if err != nil {
		t.Fatalf("draw that exited zero was refused: %v", err)
	}
}

// previewSet assesses setPath (passing original when it differs) and
// draws its preview through slayer.
func previewSet(ctx context.Context, slayer bench.Slayer, setPath, original,
	picturePath string, size *bench.Size) error {
	var err error
	if original != setPath {
		err = slayer.AssessFrom(ctx, setPath, original)
	} else {
		err = slayer.Assess(ctx, setPath)
	}
	if err != nil {
		return err
	}
	return slayer.Draw(ctx, setPath, picturePath, size)
}

// TestMockSlayerAssessesAndDraws
//
//	tests: Slayer
//	behaviour: a consumer driving Slayer assesses then draws with the requested size
//	added: 2026-12-11
func TestMockSlayerAssessesAndDraws(t *testing.T) {
	mock := mocks.NewMockSlayer(gomock.NewController(t))
	ctx := t.Context()
	size := sizeOf(t, 64, 48, 4)
	gomock.InOrder(
		mock.EXPECT().Assess(ctx, "scene.yaml").Return(nil),
		mock.EXPECT().Draw(ctx, "scene.yaml", "scene.png", size).Return(nil),
		mock.EXPECT().AssessFrom(ctx, "working.yaml", "authored.yaml").Return(nil),
		mock.EXPECT().Draw(ctx, "working.yaml", "working.png", size).Return(nil),
	)
	if err := previewSet(ctx, mock, "scene.yaml", "scene.yaml", "scene.png", size); err != nil {
		t.Fatal(err)
	}
	if err := previewSet(ctx, mock, "working.yaml", "authored.yaml", "working.png", size); err != nil {
		t.Fatal(err)
	}
}

// TestMockSlayerStopsDrawWhenAssessFails
//
//	tests: Slayer
//	behaviour: a consumer driving Slayer does not draw when assess refuses the set
//	anti-test of: TestMockSlayerAssessesAndDraws
//	added: 2026-12-11
func TestMockSlayerStopsDrawWhenAssessFails(t *testing.T) {
	mock := mocks.NewMockSlayer(gomock.NewController(t))
	ctx := t.Context()
	size := sizeOf(t, 64, 48, 4)
	refused := errors.New("set will not draw")
	mock.EXPECT().AssessFrom(ctx, "working.yaml", "authored.yaml").Return(refused)
	err := previewSet(ctx, mock, "working.yaml", "authored.yaml", "working.png", size)
	if !errors.Is(err, refused) {
		t.Fatalf("got %v, want %v", err, refused)
	}
}

// insideGenerator draws a number from low to high, the edges as often
// as not.
func insideGenerator(low, high int) *rapid.Generator[int] {
	return rapid.OneOf(rapid.IntRange(low, high),
		rapid.SampledFrom([]int{low, high}))
}

// outsideGenerator draws a number below low or above high, the step
// past each edge as often as not.
func outsideGenerator(low, high int) *rapid.Generator[int] {
	return rapid.OneOf(rapid.IntRange(low-farBeyond, low-1),
		rapid.IntRange(high+1, high+farBeyond),
		rapid.SampledFrom([]int{low - 1, high + 1}))
}

// sizeBounds gives the lowest and highest of width, height and rays.
func sizeBounds() ([axisCount]int, [axisCount]int) {
	return [axisCount]int{lowestPixels, lowestPixels, lowestRays},
		[axisCount]int{highestPixels, highestPixels, highestRays}
}

// insideValues draws a width, height and rays that are all in bounds.
func insideValues(rt *rapid.T) [axisCount]int {
	var values [axisCount]int
	lows, highs := sizeBounds()
	for axis := range values {
		values[axis] = insideGenerator(lows[axis], highs[axis]).
			Draw(rt, "inside")
	}
	return values
}

// TestPropertyNewSize
//
//	tests: NewSize, Size.Dimensions
//	behaviour: any width, height and rays in bounds are accepted and kept
//	added: 2026-12-11
func TestPropertyNewSize(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		values := insideValues(rt)
		size, err := bench.NewSize(values[0], values[1], values[raysAxis])
		if err != nil || size == nil {
			rt.Fatalf("%v in bounds was refused: %v", values, err)
		}
		width, height, rays := size.Dimensions()
		if [axisCount]int{width, height, rays} != values {
			rt.Fatalf("asked %v, held %d, %d, %d", values, width, height,
				rays)
		}
	})
}

// TestPropertyNewSizeOutside
//
//	tests: NewSize
//	behaviour: any size with one of width, height or rays out of bounds is refused
//	anti-test of: TestPropertyNewSize
//	added: 2026-12-11
func TestPropertyNewSizeOutside(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		values := insideValues(rt)
		lows, highs := sizeBounds()
		axis := rapid.IntRange(0, axisCount-1).Draw(rt, "axis")
		values[axis] = outsideGenerator(lows[axis], highs[axis]).
			Draw(rt, "outside")
		size, err := bench.NewSize(values[0], values[1], values[raysAxis])
		if err == nil || size != nil {
			rt.Fatalf("%v out of bounds on %d was taken", values, axis)
		}
	})
}
