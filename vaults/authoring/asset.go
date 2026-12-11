package authoring

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// maxVirtualPathBytes bounds one virtual path, as a filesystem bounds a
// path: 4,096 bytes, Linux's PATH_MAX.
const maxVirtualPathBytes = 4096

// digestPattern is a SHA-256 digest written as lowercase hexadecimal.
var digestPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// BundledFile is one file a .yaz carries beside its document: the SHA-256
// of its bytes, as lowercase hexadecimal. The bytes are in the archive.
type BundledFile struct {
	SHA256 string `yaml:"sha256"`
}

// ResolveAsset resolves a nested file reference from the directory of base.
// Dot and parent components are permitted within the virtual root.
func ResolveAsset(base AssetPath, reference string) (AssetPath, error) {
	if len(base) > maxVirtualPathBytes || len(reference) > maxVirtualPathBytes {
		return "", fmt.Errorf("virtual asset path exceeds %d bytes", maxVirtualPathBytes)
	}
	if err := base.validate(); err != nil {
		return "", err
	}
	for _, part := range strings.Split(reference, "/") {
		if part == "." || part == ".." {
			continue
		}
		if err := AssetPath(part).validate(); err != nil {
			return "", fmt.Errorf("asset %q reference %q: %w", base, reference, err)
		}
	}
	resolved := AssetPath(path.Join(path.Dir(string(base)), reference))
	if len(resolved) > maxVirtualPathBytes {
		return "", fmt.Errorf("virtual asset path exceeds %d bytes", maxVirtualPathBytes)
	}
	if err := resolved.validate(); err != nil {
		return "", fmt.Errorf("asset %q reference %q: %w", base, reference, err)
	}
	return resolved, nil
}

// OpenAsset opens a clean path from the document's archive, or, for a
// document that lists no files, from externalRoot. A document that lists
// files never falls back to the filesystem. A bundled file is inflated
// as it is read and its digest is checked when the read reaches its end.
func (d Document) OpenAsset(path AssetPath, externalRoot *os.Root) (io.ReadCloser, error) {
	if d.Files == nil {
		return path.Open(externalRoot)
	}
	if err := path.validate(); err != nil {
		return nil, err
	}
	file, listed := d.Files[path]
	if !listed {
		return nil, fmt.Errorf("bundled file %q: %w", path, os.ErrNotExist)
	}
	if d.source == nil {
		return nil, fmt.Errorf("bundled file %q: the document was not "+
			"read from a .yaz or gathered from a folder", path)
	}
	return d.source.open(path, file.SHA256)
}

// fileSource is where a document's listed files are read from: the .yaz
// it was decoded from, or the folder it was gathered from. Either holds
// each file to the digest the document lists as it is read.
type fileSource interface {
	open(name AssetPath, digest string) (io.ReadCloser, error)
}

// folderSource is the folder a document was gathered from.
type folderSource struct {
	folder fs.FS
}

// open is a reader of one gathered file that holds its bytes to the
// digest gathered, failing the read that reaches its end on a mismatch.
func (source folderSource) open(name AssetPath, digest string) (io.ReadCloser, error) {
	file, err := source.folder.Open(string(name))
	if err != nil {
		return nil, fmt.Errorf("bundled file %q: %w", name, err)
	}
	return &checkedReader{name: name, reader: file, sum: sha256.New(),
		digest: digest}, nil
}

// foldCollision refuses two names, or two of their folders, that differ
// only in case: a filesystem that folds case, as macOS's does by default,
// holds them as one. Virtual paths are ASCII, so lower case is the fold.
func foldCollision(names []string) error {
	seen := make(map[string]string)
	for _, name := range names {
		for part := name; part != "."; part = path.Dir(part) {
			folded := strings.ToLower(part)
			if other, ok := seen[folded]; ok && other != part {
				return fmt.Errorf("%q and %q differ only in case", other, part)
			}
			seen[folded] = part
		}
	}
	return nil
}

// validateFiles checks the files list: at least one file, clean virtual
// paths, none of them the document's own name, no two that differ only in
// case, no file used as another's directory, and a well-formed digest.
func (d Document) validateFiles() error {
	if d.Files == nil {
		return nil
	}
	if len(d.Files) == 0 {
		return fmt.Errorf("files must list at least one file")
	}
	if len(d.Files) > maxRecords {
		return fmt.Errorf("files exceed %d entries", maxRecords)
	}
	for _, key := range slices.Sorted(maps.Keys(d.Files)) {
		if len(key) > maxVirtualPathBytes {
			return fmt.Errorf("virtual asset path exceeds %d bytes", maxVirtualPathBytes)
		}
		if err := key.validate(); err != nil {
			return err
		}
		if key == DocumentName {
			return fmt.Errorf("files may not list the document %s", DocumentName)
		}
		for dir := path.Dir(string(key)); dir != "."; dir = path.Dir(dir) {
			if _, exists := d.Files[AssetPath(dir)]; exists {
				return fmt.Errorf("file %q uses file %q as a directory", key, dir)
			}
		}
		if !digestPattern.MatchString(d.Files[key].SHA256) {
			return fmt.Errorf("file %q needs a lowercase hexadecimal SHA-256", key)
		}
	}
	names := []string{DocumentName}
	for _, key := range slices.Sorted(maps.Keys(d.Files)) {
		names = append(names, string(key))
	}
	return foldCollision(names)
}

// validateAssetReference checks a reference's path, and, for a document
// that lists files, that the reference is one of them.
func (d Document) validateAssetReference(asset AssetPath) error {
	if err := asset.validate(); err != nil {
		return err
	}
	if d.Files != nil {
		if _, ok := d.Files[asset]; !ok {
			return fmt.Errorf("missing bundled file %q", asset)
		}
	}
	return nil
}
