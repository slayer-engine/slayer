package door

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"
)

// four-up's example: four movies named, drawn dry, say what the review
// film would hold and write nothing.
func Example_fourUp() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(), Directory: here,
		Now: time.Now, Environment: func(string) (string, bool) { return "", false }})
	var said bytes.Buffer
	Tool(env).Run([]string{"four-up", "a.mp4", "b.mp4", "c.mp4", "d.mp4",
		"--out", "review.mp4", "--dry-run"}, &said, &said)
	fmt.Print(said.String())
	// Output: would assemble four 1080x960 cells into review.mp4
}
