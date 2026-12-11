package door

// workload-preflight compares a stored process peak with the host
// numbers the caller gives, by render/workload's Preflight. It reads
// an identity file and a profile cache and writes one JSON estimate.
//
// It draws nothing, writes nothing and admits no work. It is not
// pre-flight, which checks Slayer's own settings and the GPU.

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/render/workload"
)

// The flags of workload-preflight, each as it was named when the tool
// stood alone. The five that take a number are the host's.
const (
	preflightCacheFlag     = "cache-home"
	preflightIdentityFlag  = "identity-file"
	preflightCapacityFlag  = "capacity-bytes"
	preflightUseFlag       = "current-use-bytes"
	preflightProcessesFlag = "processes"
	preflightFramesFlag    = "frames-per-process"
	preflightHeadroomFlag  = "headroom-bytes"
)

// preflightNumberBase and preflightNumberBits are how a numeric flag is
// read: decimal, in a 64-bit unsigned integer.
const (
	preflightNumberBase = 10
	preflightNumberBits = 64
)

// workloadPreflightHelp is workload-preflight's page.
const workloadPreflightHelp = `# workload-preflight

Loads an exact workload identity and its stored profile, then compares
its process lifetime peak with the host numbers given. Unknown evidence
stays unknown; this does not admit work or change render settings. One
JSON estimate is written. Nothing is drawn and nothing is written: the
cache is opened for reading, and a missing one is not made.

--cache-home is the absolute workload cache folder. --identity-file is
a JSON file holding the complete workload identity: five lowercase
SHA256 fields. --capacity-bytes is the host's memory and
--current-use-bytes its use now, running work included.
--processes is how many more independent process copies to consider.
--frames-per-process is reported and not multiplied.
--headroom-bytes is an explicit extra margin. All seven are required;
the numbers are unsigned integers.

Not the same as pre-flight, which checks Slayer's settings and the GPU.
`

// declareWorkloadPreflight adds the workload-preflight verb to the tool.
func declareWorkloadPreflight(made verbDeclarations) {
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("workload-preflight", verb.NoShort, "report "+
		"evidence-based memory preflight advice", workloadPreflightHelp,
		"Example_workloadPreflight", reads, workloadPreflight,
		pzm.Value(preflightCacheFlag, verb.NoShort,
			"absolute workload cache directory"),
		pzm.Value(preflightIdentityFlag, verb.NoShort,
			"JSON file containing the complete workload identity"),
		pzm.Value(preflightCapacityFlag, verb.NoShort,
			"host memory capacity in bytes"),
		pzm.Value(preflightUseFlag, verb.NoShort,
			"current host use in bytes, including running work"),
		pzm.Value(preflightProcessesFlag, verb.NoShort,
			"additional independent process copies to consider"),
		pzm.Value(preflightFramesFlag, verb.NoShort,
			"frames/workers per process, reported but not multiplied"),
		pzm.Value(preflightHeadroomFlag, verb.NoShort,
			"explicit additional margin in bytes"))
}

// workloadPreflight checks the call's flags and writes the estimate.
func workloadPreflight(call pzm.Call) error {
	if len(call.Args()) != 0 {
		return errors.New("workload-preflight: takes no positional " +
			"arguments")
	}
	host, err := preflightHost(call)
	if err != nil {
		return err
	}
	return workload.Preflight(call.Value(preflightCacheFlag),
		call.Value(preflightIdentityFlag), *host, call.Out())
}

// preflightHost is the host the call's five number flags give. It is
// nil, with the flag at fault, where one is absent or not a number.
func preflightHost(call pzm.Call) (*workload.Host, error) {
	var host workload.Host
	numbers := []struct {
		flag string
		into *uint64
	}{
		{preflightCapacityFlag, &host.CapacityBytes},
		{preflightUseFlag, &host.CurrentUseBytes},
		{preflightProcessesFlag, &host.Processes},
		{preflightFramesFlag, &host.FramesPerProcess},
		{preflightHeadroomFlag, &host.HeadroomBytes},
	}
	for _, number := range numbers {
		if !call.Given(number.flag) {
			return nil, fmt.Errorf("workload-preflight: --%s is "+
				"required", number.flag)
		}
		value, err := strconv.ParseUint(call.Value(number.flag),
			preflightNumberBase, preflightNumberBits)
		if err != nil {
			return nil, fmt.Errorf("workload-preflight: --%s must be "+
				"an unsigned integer number of bytes or count: %w",
				number.flag, err)
		}
		*number.into = value
	}
	return &host, nil
}
