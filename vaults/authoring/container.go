package authoring

// A .yaz is a zip archive. Its yaz.yaml is the authoring document, and
// the files it lists sit beside it at their virtual paths. Reading takes
// the directory and the document; a file is inflated only when it is
// opened. Writing is deterministic: the same document and files give the
// same bytes.

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
)

// DocumentName is the authoring document's name at the root of a .yaz.
const DocumentName = "yaz.yaml"

// The limits on what a .yaz holds, inflated: 256 MiB for one file and
// 1 GiB for all the listed files together. The document has its own
// limit, MaxYAMLBytes.
const (
	MaxFileBytes   = 256 << 20
	MaxBundleBytes = 1 << 30
)

// MaxArchiveBytes bounds a .yaz file itself, before any of it is read:
// every file and the document at their limits, stored, and 64 MiB for
// entry headers and the directory, which 1,025 entries with names of
// 4,096 bytes keep under 9 MiB.
const MaxArchiveBytes = MaxBundleBytes + MaxYAMLBytes + archiveHeadroomBytes

// archiveHeadroomBytes is the room MaxArchiveBytes gives headers.
const archiveHeadroomBytes = 64 << 20

// encryptedFlag is bit 0 of an entry's general purpose flags, set when
// the entry is encrypted (PKWARE's zip application note, 4.4.4).
const encryptedFlag = 0x1

// The end of central directory record closes an archive: its signature,
// its length with no comment, and where the comment's length sits in it
// (PKWARE's zip application note, 4.3.16).
const (
	endSignature     = "PK\x05\x06"
	endRecordBytes   = 22
	endCommentOffset = 20
)

// archiveDate is the one modification date every entry carries, in the
// MS-DOS form zip uses: day 1 of month 1 of 1980, the first day that form
// can say. The time is midnight, zero.
const archiveDate = 1<<5 | 1

// archiveFileMode is the one mode every entry carries, and the mode
// unpack writes files with: a regular file anyone may read.
const archiveFileMode fs.FileMode = 0o644

// deflateLevel is the one level every entry is compressed at.
const deflateLevel = flate.BestCompression

// archive is the entries of an opened .yaz by name. An entry is inflated
// only when it is opened.
type archive struct {
	entries map[string]*zip.File
}

// DecodeYAZ reads a .yaz: its directory and its yaz.yaml. A listed file
// is inflated only when OpenAsset asks for it, and its digest is checked
// as it is read. The source must stay readable while the document's files
// are read. A document that lists no files names files beside the archive.
// An archive over MaxArchiveBytes is refused before anything is read.
func DecodeYAZ(source io.ReaderAt, size int64) (Document, error) {
	if size > MaxArchiveBytes {
		return Document{}, fmt.Errorf("YAZ archive of %d bytes exceeds "+
			"%d bytes", size, MaxArchiveBytes)
	}
	entries, err := openEntries(source, size)
	if err != nil {
		return Document{}, err
	}
	data, err := readDocumentEntry(entries)
	if err != nil {
		return Document{}, err
	}
	doc, err := decodeYAML(data)
	if err != nil {
		return Document{}, err
	}
	if err := matchFiles(doc.Files, entries); err != nil {
		return Document{}, err
	}
	if doc.Files != nil {
		doc.source = &archive{entries: entries}
	}
	return doc, nil
}

// OpenYAZ opens the .yaz at name and decodes it. The file it returns stays
// open for the document's files to be read from; the caller closes it.
func OpenYAZ(name string) (Document, *os.File, error) {
	file, err := os.Open(name)
	if err != nil {
		return Document{}, nil, err
	}
	doc, err := decodeFile(file)
	if err != nil {
		file.Close()
		return Document{}, nil, fmt.Errorf("%s: %w", name, err)
	}
	return doc, file, nil
}

// decodeFile decodes an open .yaz file of the size it has now.
func decodeFile(file *os.File) (Document, error) {
	info, err := file.Stat()
	if err != nil {
		return Document{}, err
	}
	return DecodeYAZ(file, info.Size())
}

// Verify reads every listed file through once, holding each to its
// digest and its declared size. A document with no files has none to read.
func (d Document) Verify() error {
	for _, name := range slices.Sorted(maps.Keys(d.Files)) {
		file, err := d.OpenAsset(name, nil)
		if err != nil {
			return err
		}
		_, err = io.Copy(io.Discard, file)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// openEntries reads the archive's directory and checks every entry in it.
func openEntries(source io.ReaderAt, size int64) (map[string]*zip.File, error) {
	if err := checkArchiveEnd(source, size); err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(source, size)
	if err != nil {
		return nil, fmt.Errorf("read YAZ archive: %w", err)
	}
	return checkEntries(reader.File)
}

// checkArchiveEnd refuses an archive that does not end with its directory
// record, as one with bytes after it or a comment does not.
func checkArchiveEnd(source io.ReaderAt, size int64) error {
	if size < endRecordBytes {
		return fmt.Errorf("YAZ archive of %d bytes is too short", size)
	}
	record := make([]byte, endRecordBytes)
	if count, err := source.ReadAt(record, size-endRecordBytes); count < endRecordBytes {
		return fmt.Errorf("read YAZ archive end: %w", err)
	}
	if !bytes.HasPrefix(record, []byte(endSignature)) ||
		record[endCommentOffset] != 0 || record[endCommentOffset+1] != 0 {
		return errors.New("YAZ archive must end with its directory record " +
			"and no comment")
	}
	return nil
}

// checkEntries is the archive's files by name. It refuses an entry that
// checkEntry refuses, a name given twice, listed files over the total
// limit, and a tree that checkTree refuses.
func checkEntries(files []*zip.File) (map[string]*zip.File, error) {
	entries := make(map[string]*zip.File, len(files))
	directories := make(map[string]bool)
	var total uint64
	for _, file := range files {
		name, directory, err := checkEntry(file)
		if err != nil {
			return nil, err
		}
		if entries[name] != nil || directories[name] {
			return nil, fmt.Errorf("YAZ archive repeats %q", name)
		}
		if directory {
			directories[name] = true
			continue
		}
		if name != DocumentName {
			total += file.UncompressedSize64
		}
		if total > MaxBundleBytes {
			return nil, fmt.Errorf("YAZ files inflate past %d bytes", MaxBundleBytes)
		}
		entries[name] = file
	}
	return entries, checkTree(entries, directories)
}

// checkEntry is an entry's name, without a closing slash, and whether it
// is a directory. It refuses encryption, compression other than store or
// deflate, a mode that is not a plain file or directory, an unclean name,
// and a declared size over the entry's limit.
func checkEntry(file *zip.File) (string, bool, error) {
	name := strings.TrimSuffix(file.Name, "/")
	directory := name != file.Name
	mode := file.Mode()
	switch {
	case file.Flags&encryptedFlag != 0:
		return "", false, fmt.Errorf("YAZ entry %q is encrypted", file.Name)
	case file.Method != zip.Store && file.Method != zip.Deflate:
		return "", false, fmt.Errorf("YAZ entry %q uses compression "+
			"method %d, not store or deflate", file.Name, file.Method)
	case directory && mode.Type() != fs.ModeDir, !directory && !mode.IsRegular():
		return "", false, fmt.Errorf("YAZ entry %q has mode %s, not a "+
			"regular file or directory", file.Name, mode)
	case len(name) > maxVirtualPathBytes:
		return "", false, fmt.Errorf("YAZ entry name exceeds %d bytes", maxVirtualPathBytes)
	}
	if err := AssetPath(name).validate(); err != nil {
		return "", false, fmt.Errorf("YAZ entry: %w", err)
	}
	limit := uint64(MaxFileBytes)
	if name == DocumentName {
		limit = MaxYAMLBytes
	}
	if file.UncompressedSize64 > limit {
		return "", false, fmt.Errorf("YAZ entry %q declares %d bytes, over "+
			"its limit of %d", name, file.UncompressedSize64, limit)
	}
	return name, directory, nil
}

// checkTree refuses a file whose path runs through another file, a
// directory entry that no file lies under, and names, or their folders,
// that differ only in case.
func checkTree(entries map[string]*zip.File, directories map[string]bool) error {
	implied := make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			if entries[dir] != nil {
				return fmt.Errorf("YAZ entry %q runs through file %q", name, dir)
			}
			implied[dir] = true
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(directories)) {
		if !implied[dir] {
			return fmt.Errorf("YAZ directory %q holds no file", dir)
		}
	}
	names := slices.Sorted(maps.Keys(entries))
	if err := foldCollision(names); err != nil {
		return fmt.Errorf("YAZ entries %w", err)
	}
	return nil
}

// readDocumentEntry is the archive's yaz.yaml, read whole.
func readDocumentEntry(entries map[string]*zip.File) ([]byte, error) {
	file := entries[DocumentName]
	if file == nil {
		return nil, fmt.Errorf("YAZ archive has no %s", DocumentName)
	}
	reader, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", DocumentName, err)
	}
	defer reader.Close()
	data, err := readBounded(reader, MaxYAMLBytes)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", DocumentName, err)
	}
	return data, nil
}

// matchFiles refuses an archive whose files differ from the list: a file
// the list does not name, or a listed file the archive does not hold.
// With no list, the archive holds yaz.yaml alone.
func matchFiles(files map[AssetPath]BundledFile, entries map[string]*zip.File) error {
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		if _, listed := files[AssetPath(name)]; !listed && name != DocumentName {
			return fmt.Errorf("YAZ archive holds %q, which files does not list", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if entries[string(name)] == nil {
			return fmt.Errorf("files lists %q, which the archive does not hold", name)
		}
	}
	return nil
}

// open is a reader of one listed file that holds its bytes to the digest
// the document lists. The entry checks its own declared size and CRC.
func (bundle *archive) open(name AssetPath, digest string) (io.ReadCloser, error) {
	entry := bundle.entries[string(name)]
	if entry == nil {
		return nil, fmt.Errorf("bundled file %q: %w", name, os.ErrNotExist)
	}
	reader, err := entry.Open()
	if err != nil {
		return nil, fmt.Errorf("bundled file %q: %w", name, err)
	}
	return &checkedReader{name: name, reader: reader, sum: sha256.New(),
		digest: digest}, nil
}

// checkedReader reads one listed file, digesting what it reads, and fails
// the read that reaches the end when the digest is not the one listed.
type checkedReader struct {
	name   AssetPath
	reader io.ReadCloser
	sum    hash.Hash
	digest string
}

// Read reads the file and, at its end, compares the digests.
func (checked *checkedReader) Read(buffer []byte) (int, error) {
	count, err := checked.reader.Read(buffer)
	checked.sum.Write(buffer[:count])
	if err == io.EOF && hex.EncodeToString(checked.sum.Sum(nil)) != checked.digest {
		return count, fmt.Errorf("bundled file %q: SHA-256 mismatch", checked.name)
	}
	if err != nil && err != io.EOF {
		return count, fmt.Errorf("bundled file %q: %w", checked.name, err)
	}
	return count, err
}

// Close closes the entry.
func (checked *checkedReader) Close() error { return checked.reader.Close() }

// EncodeYAZ writes a .yaz: yaz.yaml first, then each listed file in name
// order, read from source and held to its digest. Every entry is deflated
// at one level and carries one date and one mode, with no extra fields,
// so the same document and files give the same bytes. A document that
// lists no files needs no source.
func EncodeYAZ(out io.Writer, doc Document, source fs.FS) error {
	data, err := encodeYAML(doc)
	if err != nil {
		return err
	}
	if doc.Files != nil && source == nil {
		return errors.New("a document that lists files needs a source to read them from")
	}
	writer := newArchiveWriter(out)
	if err := writeDocumentEntry(writer, data); err != nil {
		return err
	}
	var total int64
	for _, name := range slices.Sorted(maps.Keys(doc.Files)) {
		size, err := copyFile(writer, source, name, doc.Files[name].SHA256)
		if err != nil {
			return err
		}
		if total += size; total > MaxBundleBytes {
			return fmt.Errorf("files exceed %d bytes in all", MaxBundleBytes)
		}
	}
	return writer.Close()
}

// newArchiveWriter is a zip writer that deflates at the one level.
func newArchiveWriter(out io.Writer) *zip.Writer {
	writer := zip.NewWriter(out)
	writer.RegisterCompressor(zip.Deflate, func(target io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(target, deflateLevel)
	})
	return writer
}

// writeDocumentEntry writes the document as the archive's yaz.yaml.
func writeDocumentEntry(writer *zip.Writer, data []byte) error {
	entry, err := createEntry(writer, DocumentName)
	if err != nil {
		return err
	}
	_, err = entry.Write(data)
	return err
}

// createEntry starts an entry with the archive's one method, date and
// mode. The date is set in its MS-DOS fields, as setting Modified would
// add an extended timestamp field.
func createEntry(writer *zip.Writer, name string) (io.Writer, error) {
	header := &zip.FileHeader{Name: name, Method: zip.Deflate,
		//lint:ignore SA1019 Modified would add an extended timestamp field.
		ModifiedDate: archiveDate}
	header.SetMode(archiveFileMode)
	return writer.CreateHeader(header)
}

// copyFile writes one listed file into the archive from source, and is
// its size. It refuses a file whose bytes do not match the listed digest.
func copyFile(writer *zip.Writer, source fs.FS, name AssetPath, digest string) (int64, error) {
	input, err := source.Open(string(name))
	if err != nil {
		return 0, err
	}
	defer input.Close()
	entry, err := createEntry(writer, string(name))
	if err != nil {
		return 0, err
	}
	got, size, err := digestCopy(entry, input)
	if err != nil {
		return 0, fmt.Errorf("file %q: %w", name, err)
	}
	if got != digest {
		return 0, fmt.Errorf("file %q does not match the SHA-256 files lists", name)
	}
	return size, nil
}

// digestCopy copies a file of at most MaxFileBytes to target, and is its
// SHA-256, as lowercase hexadecimal, and its size.
func digestCopy(target io.Writer, input io.Reader) (string, int64, error) {
	sum := sha256.New()
	size, err := io.Copy(io.MultiWriter(target, sum),
		io.LimitReader(input, MaxFileBytes+1))
	if err != nil {
		return "", 0, err
	}
	if size > MaxFileBytes {
		return "", 0, fmt.Errorf("exceeds %d bytes", MaxFileBytes)
	}
	return hex.EncodeToString(sum.Sum(nil)), size, nil
}
