package named

import (
	"slices"
	"sync"

	"github.com/slayer-engine/manufactory/bdo/lantern"
	"github.com/slayer-engine/slayer/bdo"
)

// zappyKept is zappy as the assets repository defines it, once it has
// been read. It is read when first wanted, never at start-up, so that a
// settings file that does not say where the assets are fails the scene
// that wants zappy and no other.
var zappyKept struct {
	sync.Mutex
	design *lantern.Design
}

// definedZappy is zappy, the beamed lantern at the far view's middle, as
// the assets repository defines it and manufactory's constructor makes
// it. It is read once, and a failure to read it is not kept; each call
// gives a copy of its own that a view may change.
func definedZappy() (lantern.Design, error) {
	zappyKept.Lock()
	defer zappyKept.Unlock()
	if zappyKept.design == nil {
		design, err := bdo.Zappy()
		if err != nil {
			return lantern.Design{}, err
		}
		zappyKept.design = &design
	}
	copied := *zappyKept.design
	copied.Channels = slices.Clone(copied.Channels)
	return copied, nil
}
