package door

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/slayer-engine/typography"
)

// watchEmoji decodes the requested code point from the system emoji font.
func watchEmoji(text string) (image.Image, error) {
	if text == "" {
		return nil, nil
	}
	hex := strings.TrimPrefix(strings.ToUpper(text), "U+")
	code, err := strconv.ParseUint(hex, 16, 21)
	if err != nil || !utf8.ValidRune(rune(code)) {
		return nil, fmt.Errorf("give one hexadecimal emoji code point, such as 1F30A")
	}
	return typography.Emoji(typography.SystemEmojiFont, rune(code))
}
