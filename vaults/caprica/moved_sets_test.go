package caprica

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/slayer/vaults/authoring"
)

// decodeOpen decodes a .yaz the test holds open, whose files are read
// from it while it stays open.
func decodeOpen(file *os.File) (authoring.Document, error) {
	info, err := file.Stat()
	if err != nil {
		return authoring.Document{}, err
	}
	return authoring.DecodeYAZ(file, info.Size())
}

// movedSet names a file of the slayer-sets repository, read through the
// SLAYER_SETS setting, and skips the test when the fixture is unavailable.
func movedSet(t *testing.T, relative string) string {
	t.Helper()
	root := os.Getenv("SLAYER_SETS")
	if root == "" {
		t.Skip("SLAYER_SETS is not set; " + relative + " is in the slayer-sets repository")
	}
	path := filepath.Join(root, relative)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skipf("SLAYER_SETS fixture %s is missing from %s", relative, root)
	}
	return path
}
