package sources_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/slayer-engine/scrith/research"
	"github.com/slayer-engine/slayer/sources"
)

// The kernel's research data names its sources in sources.yaml, which
// sits above the kernel, so the two are held together here.
func TestTheResearchDataIsReadWholeAndNamesItsSources(t *testing.T) {
	read, err := research.Read()
	if err != nil {
		t.Fatal(err)
	}
	list, err := sources.Read("../sources.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, number := range read {
		if got := research.Value(number.Name()); got != number.Value() {
			t.Fatalf("cached %s: %g, parsed %g", number.Name(), got, number.Value())
		}
		if number.Kind() != numbers.Measured || number.From() == nil {
			t.Fatalf("%s has no measured source", number.Name())
		}
		source, ok := list.Find(number.From().Key())
		if !ok || !source.Pinned() || source.Never() != "" {
			t.Fatalf("%s source is not pinned", number.Name())
		}
		from, err := url.Parse(source.From())
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(from.Path, ".pdf") {
			if number.From().Page() <= 0 {
				t.Errorf("%s has no PDF page", number.Name())
			}
		} else if number.From().Page() != 0 || number.From().Excerpt() == "" {
			t.Errorf("%s must locate its unpaged source with an excerpt", number.Name())
		}
	}
}
