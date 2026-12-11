package catalogue

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
)

// hashLines runs catalogue hash with the arguments and returns its lines.
func hashLines(t *testing.T, args ...string) []string {
	t.Helper()
	var out, failed bytes.Buffer
	all := append([]string{"hash"}, args...)
	if tool(context.Background()).Run(all, &out, &failed) != 0 {
		t.Fatal(failed.String())
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

func TestHashPrintsAKindOnceForEachSeed(t *testing.T) {
	lines := hashLines(t, "--seeds", "1,2", "--match", "^can$")
	if len(lines) != 2 {
		t.Fatalf("want one line for each of two seeds, got %q", lines)
	}
	first, second := strings.Split(lines[0], "\t"), strings.Split(lines[1], "\t")
	if len(first) != 3 || first[0] != "can" || first[1] != "1" ||
		second[1] != "2" {
		t.Fatalf("a line is kind, seed and answer: %q", lines)
	}
}

// the same kind and seed made twice is the same answer, byte for byte.
func TestHashIsTheSameAnswerTwice(t *testing.T) {
	once := hashLines(t, "--match", "^can$")
	twice := hashLines(t, "--match", "^can$")
	if once[0] != twice[0] {
		t.Fatalf("one seed, two answers: %q and %q", once[0], twice[0])
	}
}

// anti-test of TestHashIsTheSameAnswerTwice: a hash that ignored the seed
// would pass it.
func TestHashSeesTheSeed(t *testing.T) {
	lines := hashLines(t, "--books", "--seeds", "1,2", "--match", "^plant/conifer/spruce$")
	answers := map[string]bool{}
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			t.Fatalf("malformed hash line: %q", line)
		}
		if fields[0] == "plant/conifer/spruce" {
			answers[fields[2]] = true
		}
	}
	if len(answers) != 2 {
		t.Fatalf("two seeds made one spruce: %q", lines)
	}
}

// --skip leaves out what --match would keep.
func TestHashSkipsWhatItIsToldTo(t *testing.T) {
	lines := hashLines(t, "--match", "^can$", "--skip", "^can$")
	if len(lines) != 1 || lines[0] != "" {
		t.Fatalf("a skipped kind was printed: %q", lines)
	}
}

func TestHashRefusesASeedThatIsNoNumber(t *testing.T) {
	var out, failed bytes.Buffer
	status := tool(context.Background()).Run(
		[]string{"hash", "--seeds", "one"}, &out, &failed)
	if status == 0 || out.Len() != 0 {
		t.Fatalf("a seed that is no number ran: %q", out.String())
	}
}

// --books prints a line for each option set of each species, and the
// same lines again on a second run.
func TestHashBooksPrintsLabelledLinesTwiceTheSame(t *testing.T) {
	once := hashLines(t, "--books", "--match", "^animal/whale/")
	twice := hashLines(t, "--books", "--match", "^animal/whale/")
	if strings.Join(once, "\n") != strings.Join(twice, "\n") {
		t.Fatalf("two runs disagree: %q and %q", once, twice)
	}
	for _, line := range once {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || !strings.HasPrefix(fields[0], "animal/whale/") ||
			fields[1] != "1" || fields[2] == "" {
			t.Fatalf("a book line is label, seed and answer: %q", line)
		}
	}
}

// anti-test of TestHashBooksPrintsLabelledLinesTwiceTheSame: a match
// keeps only the books it names.
func TestHashBooksMatchKeepsOnlyWhatItNames(t *testing.T) {
	kept := 0
	for _, line := range hashLines(t, "--books", "--match", "^plant/cactus/") {
		if line == "" {
			continue
		}
		kept++
		if !strings.HasPrefix(line, "plant/cactus/") {
			t.Fatalf("a book outside the match was printed: %q", line)
		}
	}
	if kept == 0 {
		t.Fatal("the match named the cactus book and kept no line of it")
	}
}

// a pattern that is not a pattern is refused before anything prints.
func TestHashRefusesASkipPatternThatDoesNotCompile(t *testing.T) {
	var out, failed bytes.Buffer
	status := tool(context.Background()).Run(
		[]string{"hash", "--skip", "("}, &out, &failed)
	if status == 0 || out.Len() != 0 {
		t.Fatalf("a bad pattern ran: %d %q", status, out.String())
	}
}

// --seeds given with nothing in it names no seed, and is refused.
func TestHashRefusesAnEmptySeedList(t *testing.T) {
	var out, failed bytes.Buffer
	status := tool(context.Background()).Run(
		[]string{"hash", "--seeds", ""}, &out, &failed)
	if status == 0 || out.Len() != 0 {
		t.Fatalf("an empty seed list ran: %d %q", status, out.String())
	}
}

func Example_hash() {
	var out, failed bytes.Buffer
	tool(context.Background()).Run(
		[]string{"hash", "--match", "^can$"}, &out, &failed)
	fields := strings.Split(out.String(), "\t")
	fmt.Println(fields[0], fields[1])
	// Output:
	// can 1
}
