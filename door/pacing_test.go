package door

import (
	"bytes"
	"errors"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/share"
	"github.com/janearc/puzzlemouth/verb"
	"go.uber.org/mock/gomock"
)

// pacedUnder runs a heavy verb that calls paced, as draw does, and says
// what paced gave it: whether there was an idler, and how many threads the
// process had while the verb ran and after it was done.
func pacedUnder(t *testing.T, arguments ...string) (idler *share.Idler, during, after int) {
	t.Helper()
	tool := pzm.New("sample", "sample", "", "", "", "")
	heavy := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.FullCPU)
	tool.Verb("work", verb.NoShort, "work", "# work", "Example_work", heavy,
		func(call pzm.Call) error {
			var restore func()
			idler, restore = paced(call)
			defer restore()
			during = runtime.GOMAXPROCS(0)
			return nil
		})
	var said, complained bytes.Buffer
	if code := tool.Run(append([]string{"work"}, arguments...), &said,
		&complained); code != 0 {
		t.Fatalf("the verb ended %d: %s", code, complained.String())
	}
	return idler, during, runtime.GOMAXPROCS(0)
}

// without --share draw takes the machine, as it always did: nothing is
// idled for and no thread is taken away.
func TestDrawWithoutAShareIsUnpaced(t *testing.T) {
	before := runtime.GOMAXPROCS(0)
	idler, during, after := pacedUnder(t)
	if idler != nil || during != before || after != before {
		t.Errorf("unpaced draw has idler %v, %d threads while it ran of %d, %d after",
			idler, during, before, after)
	}
}

// with --share the frame has an idler, the threads are lowered to the
// share's workers while it runs, and given back after.
func TestDrawGivenAShareIsPacedAndGivesTheThreadsBack(t *testing.T) {
	before := runtime.GOMAXPROCS(0)
	if before < 2 {
		t.Skip("one thread to begin with: nothing to lower")
	}
	idler, during, after := pacedUnder(t, "--share=0.25")
	if idler == nil || during != 1 || after != before {
		t.Errorf("paced draw has idler %v, %d threads while it ran (want 1), %d after (want %d)",
			idler, during, after, before)
	}
}

// anti-test of the one above: a share of all the machine's threads lowers
// none, so the lowering is the share's and not a habit of paced.
func TestDrawGivenAWholeMachineKeepsItsThreads(t *testing.T) {
	before := runtime.GOMAXPROCS(0)
	_, during, after := pacedUnder(t, "--share="+strconv.Itoa(before))
	if during != before || after != before {
		t.Errorf("a whole machine's share left %d threads while it ran of %d, %d after",
			during, before, after)
	}
}

// a frame that fails ends its unit, as one that is drawn does: the next
// Begin is not refused for the one before it, and the error is the
// frame's own.
func TestAFailedPacedFrameEndsItsUnit(t *testing.T) {
	granted, err := share.New(1)
	if err != nil {
		t.Fatal(err)
	}
	pace := granted.Idler()
	boom := errors.New("the frame failed")
	source := NewMocksource(gomock.NewController(t))
	source.EXPECT().Frame(gomock.Any(), gomock.Any()).Return(nil, boom).Times(2)
	run := runner{ctx: t.Context(), now: time.Now, pace: pace}
	tools := &kit{source: source}
	for attempt := range 2 {
		if _, err := run.frame(tools, nothing, nothing); !errors.Is(err, boom) {
			t.Fatalf("attempt %d gave %v, want the frame's own error", attempt, err)
		}
	}
}
