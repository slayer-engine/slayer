package demo

import (
	"bytes"
	"strings"
	"testing"
)

// List says each shipped demo by name, then each smoke by number.
func TestListSaysTheDemosThenTheSmokes(t *testing.T) {
	var said bytes.Buffer
	if err := List(&said); err != nil {
		t.Fatal(err)
	}
	text := said.String()
	demos, smokes := strings.Index(text, "orbital:"),
		strings.Index(text, "\n1: ")
	if demos != nothing || smokes < one {
		t.Fatalf("orbital at %d, smoke 1 at %d in %s", demos, smokes, text)
	}
}

// ReadCatalogue reads the embedded menu: its demos and its preview.
func TestReadCatalogueReadsTheEmbeddedMenu(t *testing.T) {
	menu, err := ReadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	if len(menu.Demos) == nothing || menu.Preview.Width == nothing {
		t.Fatalf("menu is empty: %+v", menu)
	}
}

// the anti-test: a preview past its sample budget is refused before any
// picture is allocated.
// anti-test of TestReadCatalogueReadsTheEmbeddedMenu
func TestCheckSamplesRefusesPastTheBudget(t *testing.T) {
	given := Preview{Width: 4, Height: 4, SampleBudget: 16}
	if err := given.CheckSamples(one); err != nil {
		t.Fatal(err)
	}
	err := given.CheckSamples(halves)
	if err == nil || !strings.Contains(err.Error(), "sample budget") {
		t.Fatalf("a preview past its budget was allowed: %v", err)
	}
}
