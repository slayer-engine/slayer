package sources

// Verify holds the measured numbers of the research data to the sources
// they cite: each source pinned in the list and on the shelf at its pin,
// the text the data quotes on the page it names, and the value the data
// holds the one that text says. The pages of a pdf are read by poppler's
// pdftotext, which must be on PATH.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/janearc/puzzlemouth/numbers"
)

// pdfSuffix is how a paged source's file is named.
const pdfSuffix = ".pdf"

// doubled is the bits a float64 holds, as strconv asks to be told.
const doubled = 64

// unpaged is the page of a source that is not paged: none.
const unpaged = 0

// Verify holds every number in data to its source, and says why of each
// that does not hold, joined; it is nil when every number holds. The
// sources are read from the shelf given.
func Verify(list List, shelf Shelf, data numbers.Numbers) error {
	var failed []error
	for _, number := range data {
		if err := verified(list, shelf, number); err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

// Cited is the source of the list a number cites, or why the number
// cites none that can be fetched: it names none, or names one the list
// does not hold or never fetches.
func Cited(list List, number numbers.Number) (Source, error) {
	if number.From() == nil {
		return Source{}, fmt.Errorf("%s: no source is named", number.Name())
	}
	source, found := list.Find(number.From().Key())
	if !found || source.Never() != "" {
		return Source{}, fmt.Errorf("%s: %s is not a source on the shelf",
			number.Name(), number.From().Key())
	}
	return source, nil
}

// whereIn is where a number was found, as Verify says it.
func whereIn(from numbers.Source) string {
	if from.Page() == unpaged {
		return "in " + from.Key()
	}
	return fmt.Sprintf("on page %d of %s", from.Page(), from.Key())
}

// verified is nothing when a number's source is on the shelf as pinned,
// its page holds the text, and the text says the number; otherwise what
// is wrong.
func verified(list List, shelf Shelf, number numbers.Number) error {
	source, err := Cited(list, number)
	if err != nil {
		return err
	}
	from := *number.From()
	if _, err := shelf.Check(source); err != nil {
		return fmt.Errorf("%s: %w", number.Name(), err)
	}
	page, err := pageOf(shelf.Path(source), from.Page())
	if err != nil {
		return fmt.Errorf("%s: %w", number.Name(), err)
	}
	if from.Excerpt() != "" {
		if !strings.Contains(page, from.Excerpt()) {
			return fmt.Errorf("%s: source excerpt %q is not %s", number.Name(),
				from.Excerpt(), whereIn(from))
		}
		page = from.Excerpt()
	}
	return holdsText(number, from, page)
}

// holdsText is nothing when the page holds the text the number quotes
// and the text says the number's value; otherwise what is wrong.
func holdsText(number numbers.Number, from numbers.Source, page string) error {
	if !strings.Contains(page, from.Text()) {
		return fmt.Errorf("%s: %q is not %s", number.Name(), from.Text(),
			whereIn(from))
	}
	value, err := strconv.ParseFloat(from.Text(), doubled)
	if err != nil || value != number.Value() {
		return fmt.Errorf("%s: the page says %s, the data holds %v",
			number.Name(), from.Text(), number.Value())
	}
	return nil
}

// pageOf is the text of one page of a pdf, as poppler lays it out, or the
// whole of a source that is not paged.
func pageOf(path string, page int) (string, error) {
	if !strings.HasSuffix(path, pdfSuffix) {
		whole, err := os.ReadFile(path)
		return string(whole), err
	}
	numbered := strconv.Itoa(page)
	laid, err := exec.Command("pdftotext", "-layout", "-f", numbered,
		"-l", numbered, path, "-").Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext could not read page %d of %s "+
			"(brew install poppler): %w", page, path, err)
	}
	return string(laid), nil
}
