package catalogue

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
)

// threeKinds is a report of three kinds in two families, given in the
// order a real report gives them.
func threeKinds() []manufacture.Maturity {
	return []manufacture.Maturity{
		{Name: "barge", Family: "boat", Parts: 3, Pieces: 9, MeshFaces: 40, Looks: 2, Lights: 1,
			Details: []string{"hull", "quick"}, Size: [3]float64{1.25, 2, 30.04},
			Measured: []string{"barge-beam"}, Picked: []string{"barge-paint", "barge-rake"}},
		{Name: "cart", Family: "wagon", Parts: 7, Pieces: 8, Details: []string{"quick"}},
		{Name: "skiff", Family: "boat", Parts: 1, Pieces: 2, Details: []string{"quick"},
			Picked: []string{"skiff-thwart"}},
	}
}

// maturityLines prints rows and returns the lines with spaces condensed.
func maturityLines(rows []manufacture.Maturity, listed bool) []string {
	var out strings.Builder
	writeMaturity(&out, rows, listed)
	var got []string
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		got = append(got, strings.Join(strings.Fields(line), " "))
	}
	return got
}

// TestMaturityPrintsEveryKindInColumns checks the heading and each
// kind's line, number for number, when nothing is asked for.
func TestMaturityPrintsEveryKindInColumns(t *testing.T) {
	got := maturityLines(threeKinds(), false)
	want := []string{
		"kind family parts pieces mesh faces looks lights details size, metres measured picked",
		"barge boat 3 9 40 2 1 hull quick 1.2 x 2.0 x 30.0 1 2",
		"cart wagon 7 8 0 0 0 quick 0.0 x 0.0 x 0.0 0 0",
		"skiff boat 1 2 0 0 0 quick 0.0 x 0.0 x 0.0 0 1",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("output:\n%s", strings.Join(got, "\n"))
	}
}

// TestMaturityListsTheNumbersWhenAsked checks that listing puts each
// kind's measured names and then its picked names under its line, and
// that without it none is printed.
func TestMaturityListsTheNumbersWhenAsked(t *testing.T) {
	rows := threeKinds()
	got := maturityLines(rows[:2], true)
	want := []string{
		"barge boat 3 9 40 2 1 hull quick 1.2 x 2.0 x 30.0 1 2",
		"measured: barge-beam",
		"picked: barge-paint",
		"picked: barge-rake",
		"cart wagon 7 8 0 0 0 quick 0.0 x 0.0 x 0.0 0 0",
	}
	if strings.Join(got[1:], "\n") != strings.Join(want, "\n") {
		t.Errorf("output:\n%s", strings.Join(got, "\n"))
	}
	plain := maturityLines(rows[:1], false)
	if len(plain) != 2 {
		t.Errorf("without the switch the verb printed %d lines", len(plain))
	}
}

// TestMaturityReportFailureWritesNothing checks that a failure is named
// and leaves the caller's output untouched.
func TestMaturityReportFailureWritesNothing(t *testing.T) {
	failing := func() ([]manufacture.Maturity, error) { return threeKinds(), errors.New("the table is broken") }
	var out strings.Builder
	err := reportMaturity(&out, failing, false)
	if err == nil || err.Error() != "catalogue maturity: the table is broken" || out.Len() != 0 {
		t.Errorf("error %v, stdout %q", err, out.String())
	}
}

// TestMaturitySetsItsColumnsTwoSpacesApart checks the output as printed,
// not word by word: each column is as wide as its widest cell and two
// spaces stand before the next.
func TestMaturitySetsItsColumnsTwoSpacesApart(t *testing.T) {
	var out strings.Builder
	writeMaturity(&out, threeKinds()[2:], true)
	want := "kind   family  parts  pieces  mesh faces  looks  lights  details  size, metres     measured  picked\n" +
		"skiff  boat    1      2       0           0      0       quick    0.0 x 0.0 x 0.0  0         1\n" +
		"       picked: skiff-thwart\n"
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}

// Example_maturity shows the refusal for an unsupported flag.
func Example_maturity() {
	var out, failed bytes.Buffer
	status := tool(context.Background()).Run([]string{"maturity", "--colour"}, &out, &failed)
	fmt.Println(status != 0, out.Len() == 0,
		strings.Contains(failed.String(), "unknown flag: --colour"))
	// Output: true true true
}
