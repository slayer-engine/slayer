package authoring

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// partMark ends the name of the folder unpack writes before it takes the
// target's place.
const partMark = ".part"

// unpackFolderMode is the mode unpack makes folders with: a folder anyone
// may read.
const unpackFolderMode fs.FileMode = 0o755

// Gather reads a bundle folder for packing: its yaz.yaml, which lists no
// files, and every regular file beside it or below, each digested into
// the document's files, which it then reads from the folder. It leaves
// out dotfiles, dot-folders and the paths in leave, and is what it left.
// It refuses a link or any entry that is neither a regular file nor a
// folder, and validates the document as DecodeYAZ would.
func Gather(source fs.FS, leave ...AssetPath) (Document, []string, error) {
	doc, err := readFolderDocument(source)
	if err != nil {
		return Document{}, nil, err
	}
	files, skipped, err := digestFolder(source, leave)
	if err != nil {
		return Document{}, nil, err
	}
	if len(files) > 0 {
		doc.Files, doc.source = files, folderSource{folder: source}
	}
	if err := doc.Validate(); err != nil {
		return Document{}, nil, err
	}
	return doc, skipped, nil
}

// readFolderDocument is the folder's yaz.yaml, refused if it lists files:
// packing lists them.
func readFolderDocument(source fs.FS) (Document, error) {
	file, err := source.Open(DocumentName)
	if err != nil {
		return Document{}, err
	}
	defer file.Close()
	doc, err := DecodeYAML(file)
	if err != nil {
		return Document{}, fmt.Errorf("%s: %w", DocumentName, err)
	}
	if doc.Files != nil {
		return Document{}, fmt.Errorf("%s lists files, and packing "+
			"lists them itself", DocumentName)
	}
	return doc, nil
}

// digestFolder is every regular file under source but the root yaz.yaml
// and what it leaves out, by virtual path, with its digest, within the
// archive's limits, and the names it left out, a folder once.
func digestFolder(source fs.FS, leave []AssetPath) (map[AssetPath]BundledFile, []string, error) {
	files := make(map[AssetPath]BundledFile)
	var skipped []string
	var total int64
	err := fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if left(name, leave) {
			skipped = append(skipped, name)
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%q is a %s, not a regular file", name, entry.Type())
		}
		if name == DocumentName {
			return nil
		}
		digest, size, err := digestFile(source, name)
		if err != nil {
			return err
		}
		if total += size; total > MaxBundleBytes {
			return fmt.Errorf("files exceed %d bytes in all", MaxBundleBytes)
		}
		files[AssetPath(name)] = BundledFile{SHA256: digest}
		return nil
	})
	return files, skipped, err
}

// left is whether packing leaves a path out: a dotfile or dot-folder at
// any depth, or a path it was asked to leave.
func left(name string, leave []AssetPath) bool {
	base := path.Base(name)
	return name != "." && strings.HasPrefix(base, ".") ||
		slices.Contains(leave, AssetPath(name))
}

// digestFile is one file's digest and size.
func digestFile(source fs.FS, name string) (string, int64, error) {
	file, err := source.Open(name)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()
	digest, size, err := digestCopy(io.Discard, file)
	if err != nil {
		return "", 0, fmt.Errorf("file %q: %w", name, err)
	}
	return digest, size, nil
}

// Unpack writes a document read from a .yaz into an empty folder: its
// yaz.yaml with no files list, ready for Gather, and each listed file at
// its virtual path, held to its digest as it is read. It refuses a folder
// that holds anything.
func Unpack(doc Document, target *os.Root) error {
	present, err := fs.ReadDir(target.FS(), ".")
	if err != nil {
		return err
	}
	if len(present) > 0 {
		return errors.New("unpack needs an empty folder")
	}
	unlisted := doc
	unlisted.Files = nil
	data, err := encodeYAML(unlisted)
	if err != nil {
		return err
	}
	if err := target.WriteFile(DocumentName, data, archiveFileMode); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(doc.Files)) {
		if err := unpackFile(doc, target, name); err != nil {
			return err
		}
	}
	return nil
}

// UnpackFolder unpacks a document into folder whole or not at all: into a
// new folder beside it, gathered again and held to the files list, then
// renamed into place. The folder must be absent or empty. On a failure
// nothing new is left at folder or beside it.
func UnpackFolder(doc Document, folder string) error {
	if err := CheckUnpackFolder(folder); err != nil {
		return err
	}
	part, err := os.MkdirTemp(filepath.Dir(folder),
		"."+filepath.Base(folder)+".*"+partMark)
	if err != nil {
		return err
	}
	err = unpackChecked(doc, part)
	if err == nil {
		err = os.Chmod(part, unpackFolderMode)
	}
	if err == nil {
		err = takePlace(part, folder)
	}
	if err != nil {
		os.RemoveAll(part)
	}
	return err
}

// CheckUnpackFolder refuses a folder that holds anything; an absent one
// is made by the unpack.
func CheckUnpackFolder(folder string) error {
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("%s is not empty", folder)
	}
	return nil
}

// unpackChecked unpacks into part and gathers it again: the files there
// must be the files the document lists, by name and digest.
func unpackChecked(doc Document, part string) error {
	root, err := os.OpenRoot(part)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := Unpack(doc, root); err != nil {
		return err
	}
	gathered, _, err := Gather(root.FS())
	if err != nil {
		return err
	}
	if !maps.Equal(gathered.Files, doc.Files) {
		return errors.New("the unpacked folder does not hold the files " +
			"the archive lists")
	}
	return nil
}

// takePlace renames part to folder, first removing folder if it is there
// and empty: a rename does not replace a folder.
func takePlace(part, folder string) error {
	if err := os.Remove(folder); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Rename(part, folder)
}

// unpackFile writes one listed file beneath target, making its folders.
func unpackFile(doc Document, target *os.Root, name AssetPath) error {
	input, err := doc.OpenAsset(name, nil)
	if err != nil {
		return err
	}
	defer input.Close()
	local, err := filepath.Localize(string(name))
	if err != nil {
		return err
	}
	if err := target.MkdirAll(filepath.Dir(local), unpackFolderMode); err != nil {
		return err
	}
	output, err := target.OpenFile(local, os.O_WRONLY|os.O_CREATE|os.O_EXCL, archiveFileMode)
	if err != nil {
		return err
	}
	_, err = io.Copy(output, input)
	if closeErr := output.Close(); err == nil {
		err = closeErr
	}
	return err
}
