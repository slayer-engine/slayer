package searching

import (
	"fmt"
	"path/filepath"

	"github.com/slayer-engine/scrith/slayerconfig"
)

// dataRootSetting names the setting that holds slayer's data folder. This
// code reads it from the environment: `slayer` puts the settings file's
// value there before any verb runs; another command must have it set in
// the environment.
const dataRootSetting = "SLAYER_DATA"

// inDataRoot is the path a screenplay names for a file of data. An absolute
// path is kept as given. A relative path is under root, and with no root it
// is refused, saying which setting would name one.
func inDataRoot(path, root string) (string, error) {
	if path == "" || filepath.IsAbs(path) {
		return path, nil
	}
	if root == "" {
		return "", fmt.Errorf("%q is relative to slayer's data folder: "+
			"set %s to that folder", path, dataRootSetting)
	}
	return filepath.Join(root, path), nil
}

// dataPath is inDataRoot with the root the data setting names.
func dataPath(path string) (string, error) {
	return inDataRoot(path, slayerconfig.Getenv(dataRootSetting))
}
