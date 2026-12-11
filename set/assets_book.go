package set

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/slayer-engine/scrith/slayerconfig"
)

// assetsScheme begins a file a scene names by where it is in the assets
// repository, as the assets setting says, and not by a path from the
// scene: a particular creature kept in assets, such as one of the
// pterosaur's poses, is read this way.
const assetsScheme = "assets:"

// assetsRoot is the root of the assets repository, from the assets
// setting. It is a variable so a test can give it another place.
var assetsRoot = func() (string, error) {
	return slayerconfig.Lookup(slayerconfig.AssetsVariable)
}

// assetsFile is the path of a file a scene names under the assets
// scheme, and whether it names one. A scene that names one when the
// assets setting is empty, or one that climbs out of the repository, is
// refused.
func assetsFile(file string) (string, bool, error) {
	under, named := strings.CutPrefix(file, assetsScheme)
	if !named {
		return "", false, nil
	}
	root, err := assetsRoot()
	if err != nil {
		return "", true, err
	}
	if root == "" {
		return "", true, fmt.Errorf("%q names a file in the assets "+
			"repository, and the assets setting (%s) is not set", file,
			slayerconfig.AssetsVariable)
	}
	path := filepath.Join(root, filepath.FromSlash(under))
	if relative, err := filepath.Rel(root, path); err != nil ||
		strings.HasPrefix(relative, "..") {
		return "", true, fmt.Errorf("%q climbs out of the assets repository", file)
	}
	return path, true, nil
}
