package door

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

// stem-performance's example: a score of two and a half seconds, drawn
// dry, says what would be authored from it and writes nothing.
func Example_stemPerformance() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(), Directory: here,
		Now: time.Now, Environment: func(string) (string, bool) { return "", false }})
	var said bytes.Buffer
	Tool(env).Run([]string{"stem-performance", "testdata/stem-score.json",
		"--dry-run"}, &said, &said)
	fmt.Print(strings.ReplaceAll(said.String(), here, "."))
	// Output: would author 2.500 seconds from ./testdata/stem-score.json
}
