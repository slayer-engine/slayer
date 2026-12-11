package door

import (
	"runtime"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/share"
)

// paced is how draw keeps to a share it was given: with --share, one idler
// that holds each frame to the share, and the process's threads held to the
// share's workers for the run, which the returned function undoes. A frame
// is draw's unit of work, as it is what the film's meter counts and the
// frames a second Barkeep shows. Without --share draw is unpaced and takes
// the machine, as it always did: there is no idler, and nothing to undo.
//
// The threads are only ever lowered: a cap already below the share's
// workers is kept, so the work goes slower and never harder.
func paced(call pzm.Call) (*share.Idler, func()) {
	if !call.Given("share") {
		return nil, func() {}
	}
	granted := call.Share()
	restore := func() {}
	if workers := granted.Workers(); workers < runtime.GOMAXPROCS(0) {
		previous := runtime.GOMAXPROCS(workers)
		restore = func() { runtime.GOMAXPROCS(previous) }
	}
	return granted.Idler(), restore
}
