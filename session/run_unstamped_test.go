package session

import "io"

// run is stampedRun with the zero Stamp, which asks no scrooge and gives
// the draw no settings: what the tests of a run want unless they say so.
func run(arguments []string, said, wrong io.Writer) int {
	return stampedRun(Stamp{}, arguments, said, wrong)
}

// sequenceRun is stampedSequenceRun with the zero Stamp.
func sequenceRun(arguments []string, out, wrong io.Writer) int {
	return stampedSequenceRun(Stamp{}, arguments, out, wrong)
}
