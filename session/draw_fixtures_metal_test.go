//go:build draw && darwin

package session

import "testing"

func TestDrawFixturesMetal(t *testing.T) {
	root := drawFixtureRoot(t)
	requireCommandDevice(t)
	for _, fixture := range drawFixtures {
		if fixture.metal {
			t.Run(fixture.name, func(t *testing.T) {
				drawFixturePicture(t, root, fixture, "gpu-native")
			})
		}
	}
}
