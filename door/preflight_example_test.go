package door

import (
	"context"
	"os"
	"time"
)

func Example_preflight() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(), Directory: here,
		Environment: func(string) (string, bool) { return "", false }, Now: time.Now})
	Tool(env).Run([]string{"pre-flight", "--dry-run"}, os.Stdout, os.Stderr)
	// Output: would check Slayer settings and probe the cache and render root
}

func Example_testSlay() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(), Directory: here,
		Environment: func(string) (string, bool) { return "", false }, Now: time.Now})
	Tool(env).Run([]string{"test-slay", "--dry-run"}, os.Stdout, os.Stderr)
	// Output: would draw a clay-ball PNG under the render root
}
