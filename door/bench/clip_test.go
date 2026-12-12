package bench

import (
	"strings"
	"testing"
	"unicode/utf8"

	"pgregory.net/rapid"
)

const (
	// documentedTail is the tail limit as the doc comment states it, restated
	// so a wrong package constant is caught.
	documentedTail = 600

	// prefixRunesMax is the most runes prepended before a split rune.
	prefixRunesMax = 250

	// continuationRunMax is the most extra continuation bytes past the tail.
	continuationRunMax = 200
)

// bytesOf gives the bytes of text.
func bytesOf(text string) []byte {
	return []byte(text)
}

// TestWithinIncludesEdges
//
//	tests: within
//	behaviour: values at or between low and high are reported inside
//	added: 2026-12-11
func TestWithinIncludesEdges(t *testing.T) {
	for _, value := range []int{lowestPixels, 64, highestPixels} {
		if !within(value, lowestPixels, highestPixels) {
			t.Fatalf("%d was outside %d..%d", value, lowestPixels, highestPixels)
		}
	}
}

// TestWithinExcludesPastEdges
//
//	tests: within
//	behaviour: values one below low or one above high are reported outside
//	anti-test of: TestWithinIncludesEdges
//	added: 2026-12-11
func TestWithinExcludesPastEdges(t *testing.T) {
	for _, value := range []int{lowestPixels - 1, highestPixels + 1} {
		if within(value, lowestPixels, highestPixels) {
			t.Fatalf("%d was inside %d..%d", value, lowestPixels, highestPixels)
		}
	}
}

// TestClipEndLimit
//
//	tests: clipEnd
//	behaviour: 601 bytes lose their first byte and keep the last 600
//	added: 2026-12-11
func TestClipEndLimit(t *testing.T) {
	if longestTail != documentedTail {
		t.Fatalf("tail is %d, documented %d", longestTail, documentedTail)
	}
	whole := strings.Repeat("x", longestTail)
	over := "y" + whole
	if got := clipEnd(bytesOf(over)); got != whole {
		t.Fatalf("601 bytes gave %d bytes, want the last 600", len(got))
	}
}

// TestClipEndAtLimitKeepsAll
//
//	tests: clipEnd
//	behaviour: exactly 600 bytes are kept whole and not cut
//	anti-test of: TestClipEndLimit
//	added: 2026-12-11
func TestClipEndAtLimitKeepsAll(t *testing.T) {
	whole := strings.Repeat("x", longestTail)
	if got := clipEnd(bytesOf(whole)); got != whole {
		t.Fatalf("600 bytes were cut to %d", len(got))
	}
}

// TestClipEndRuneBoundary
//
//	tests: clipEnd
//	behaviour: a cut inside a rune moves on to the next rune, keeping text valid
//	added: 2026-12-11
func TestClipEndRuneBoundary(t *testing.T) {
	rest := strings.Repeat("x", longestTail-1)
	got := clipEnd(bytesOf("世" + rest))
	if got != rest {
		t.Fatalf("cut inside a rune gave %d bytes, want %d", len(got), len(rest))
	}
}

// TestClipEndRuneWithinLimitIsKept
//
//	tests: clipEnd
//	behaviour: 600 bytes that start with a whole rune are kept, rune included
//	anti-test of: TestClipEndRuneBoundary
//	added: 2026-12-11
func TestClipEndRuneWithinLimitIsKept(t *testing.T) {
	whole := "世" + strings.Repeat("x", longestTail-3)
	if got := clipEnd(bytesOf(whole)); got != whole {
		t.Fatal("600 bytes starting with a rune were cut")
	}
}

// piecesGenerator draws text made of one-, two-, three- and four-byte
// runes, from nothing to about three thousand bytes.
func piecesGenerator() *rapid.Generator[string] {
	pieces := rapid.SampledFrom([]string{"a", "é", "世", "\U0001f600"})
	return rapid.Map(rapid.SliceOfN(pieces, 0, 750), func(each []string) string {
		return strings.Join(each, "")
	})
}

// TestPropertyClipEndText
//
//	tests: clipEnd
//	behaviour: clipped valid text is at most 600 bytes, valid, a suffix, no loss beyond need
//	added: 2026-12-11
func TestPropertyClipEndText(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		text := piecesGenerator().Draw(rt, "text")
		got := clipEnd(bytesOf(text))
		if len(got) > longestTail || !utf8.ValidString(got) {
			rt.Fatalf("clip of %d bytes gave %d bytes, valid %v",
				len(text), len(got), utf8.ValidString(got))
		}
		if !strings.HasSuffix(text, got) {
			rt.Fatal("clip is not a suffix of its input")
		}
		if len(text) <= longestTail && got != text {
			rt.Fatal("short text was cut")
		}
		if len(text) > longestTail && len(got) < longestTail-utf8.UTFMax {
			rt.Fatalf("clip of %d bytes kept only %d", len(text), len(got))
		}
	})
}

// TestPropertyClipEndTextSplitRuneDropsPrefixAndPartialRune
//
//	tests: clipEnd
//	behaviour: valid text split inside a multibyte rune drops the prefix and split rune
//	anti-test of: TestPropertyClipEndText
//	added: 2026-12-11
func TestPropertyClipEndTextSplitRuneDropsPrefixAndPartialRune(t *testing.T) {
	multiRunes := rapid.SampledFrom([]string{"é", "世", "\U0001f600"})
	prefixUnit := rapid.SampledFrom([]string{"a", "é", "世", "\U0001f600"})
	rapid.Check(t, func(rt *rapid.T) {
		prefixCount := rapid.IntRange(1, prefixRunesMax).Draw(rt, "prefixCount")
		prefixPieces := rapid.SliceOfN(prefixUnit, prefixCount, prefixCount).Draw(rt, "prefix")
		boundaryRune := multiRunes.Draw(rt, "boundaryRune")
		runeBytes := len(boundaryRune)
		// Place the cut strictly inside boundaryRune.
		keptFromRune := rapid.IntRange(1, runeBytes-1).Draw(rt, "keptFromRune")
		tail := strings.Repeat("x", longestTail-keptFromRune)
		text := strings.Join(prefixPieces, "") + boundaryRune + tail

		rawTail := text[len(text)-longestTail:]
		if utf8.ValidString(rawTail) {
			rt.Fatalf("test construction error: raw 600-byte tail was valid")
		}
		got := clipEnd(bytesOf(text))
		if got == "" || len(got) >= longestTail {
			rt.Fatalf("split rune clip gave %d bytes, want strictly under %d",
				len(got), longestTail)
		}
		if got != tail {
			rt.Fatalf("split rune clip kept %d bytes, want %d tail bytes",
				len(got), len(tail))
		}
		if !utf8.ValidString(got) {
			rt.Fatal("split rune clip produced invalid utf8")
		}
	})
}

// TestPropertyClipEndBytes
//
//	tests: clipEnd
//	behaviour: bytes with a rune start in the tail keep a non-empty rune-start suffix
//	added: 2026-12-11
func TestPropertyClipEndBytes(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		given := rapid.SliceOfN(rapid.Byte(), 0, 2000).Draw(rt, "bytes")
		got := clipEnd(given)
		if len(got) > longestTail || !strings.HasSuffix(string(given), got) {
			rt.Fatalf("clip of %d bytes gave %d bytes", len(given), len(got))
		}
		if got != "" && !utf8.RuneStart(got[0]) {
			rt.Fatal("clip starts inside a rune")
		}
		tailStart := max(0, len(given)-longestTail)
		hasStart := false
		for _, b := range given[tailStart:] {
			if utf8.RuneStart(b) {
				hasStart = true
				break
			}
		}
		if hasStart && got == "" {
			rt.Fatal("clip returned empty despite a rune start in the tail")
		}
		if len(got) > 0 {
			cut := len(given) - len(got)
			for i := tailStart; i < cut; i++ {
				if utf8.RuneStart(given[i]) {
					rt.Fatalf("clip skipped over a rune start at offset %d", i)
				}
			}
		}
	})
}

// TestPropertyClipEndBytesContinuationTailClipsEmpty
//
//	tests: clipEnd
//	behaviour: bytes whose last 600 bytes are only continuation bytes return empty
//	anti-test of: TestPropertyClipEndBytes
//	added: 2026-12-11
func TestPropertyClipEndBytesContinuationTailClipsEmpty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		prefix := rapid.SliceOfN(rapid.Byte(), 1, 200).Draw(rt, "prefix")
		extra := rapid.IntRange(0, continuationRunMax).Draw(rt, "extra")
		conts := rapid.SliceOfN(rapid.ByteRange(0x80, 0xbf),
			longestTail+extra, longestTail+extra).Draw(rt, "continuations")
		given := append(prefix, conts...)
		if got := clipEnd(given); got != "" {
			rt.Fatalf("all-continuation tail gave %d bytes, want empty", len(got))
		}
	})
}
