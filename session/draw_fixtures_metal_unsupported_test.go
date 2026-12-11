//go:build draw && !darwin

package session

import "testing"

func TestDrawFixturesMetal(t *testing.T) {
	t.Skip("native Metal draw fixtures require macOS")
}
