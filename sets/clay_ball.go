// Package sets holds the embedded golden set used by test-slay.
package sets

import _ "embed"

//go:embed clay-ball.yaml
var clayBall string

// ClayBall returns the clay-ball set as an owned byte slice.
func ClayBall() []byte { return []byte(clayBall) }
