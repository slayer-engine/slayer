package authoring_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"io"
	"io/fs"
	"math/rand/v2"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/slayer-engine/slayer/vaults/authoring"
)

// bundleScene and bundleProfile are the small bundle's two files.
const (
	bundleScene   = "scene: {name: bundle}\n"
	bundleProfile = "# a profile\n"
)

// bundleSource is a small bundle folder: a yaz.yaml that lists no files,
// the scene it names, and a profile in a folder below.
func bundleSource() fstest.MapFS {
	return fstest.MapFS{
		authoring.DocumentName: {Data: []byte(valid)},
		"system.yaml":          {Data: []byte(bundleScene)},
		"profiles/fish.yaml":   {Data: []byte(bundleProfile)},
	}
}

// packed is source packed as slayer vaults pack packs a folder.
func packed(t *testing.T, source fs.FS) []byte {
	t.Helper()
	doc, _, err := authoring.Gather(source)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := authoring.EncodeYAZ(&out, doc, source); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// reading is data as DecodeYAZ takes it.
func reading(data []byte) (io.ReaderAt, int64) {
	return bytes.NewReader(data), int64(len(data))
}

// digestOf is the SHA-256 of text, as files lists it.
func digestOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// plainYAML is the yaz.yaml an archive holds.
func plainYAML(t *testing.T, archive []byte) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	file, err := reader.Open(authoring.DocumentName)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// forgedEntry is one entry of an archive the tests write by hand: its
// header and its bytes, written raw, as the header says, when raw is set.
type forgedEntry struct {
	header zip.FileHeader
	data   []byte
	raw    bool
}

// forge writes an archive of the entries, in order, as given.
func forge(t *testing.T, entries ...forgedEntry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		header := entry.header
		create := writer.CreateHeader
		if entry.raw {
			create = writer.CreateRaw
		}
		target, err := create(&header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := target.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

// plain is a deflated entry of name holding data.
func plain(name string, data []byte) forgedEntry {
	return forgedEntry{header: zip.FileHeader{Name: name, Method: zip.Deflate},
		data: data}
}

// withMode is the entry with its mode set.
func withMode(entry forgedEntry, mode fs.FileMode) forgedEntry {
	entry.header.SetMode(mode)
	return entry
}

// declared is a stored entry of one byte that declares size bytes.
func declared(name string, size uint64) forgedEntry {
	return forgedEntry{header: zip.FileHeader{Name: name, Method: zip.Store,
		UncompressedSize64: size, CompressedSize64: 1}, data: []byte{0},
		raw: true}
}

// listing is a yaz.yaml entry for the valid document, its files list the
// names given with their digests. With no names it lists no files.
func listing(t *testing.T, files map[string]string) forgedEntry {
	t.Helper()
	doc, err := authoring.DecodeYAML(strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) > 0 {
		doc.Files = make(map[authoring.AssetPath]authoring.BundledFile)
	}
	for name, digest := range files {
		doc.Files[authoring.AssetPath(name)] = authoring.BundledFile{SHA256: digest}
	}
	var out bytes.Buffer
	if err := authoring.EncodeYAML(&out, doc); err != nil {
		t.Fatal(err)
	}
	return plain(authoring.DocumentName, out.Bytes())
}

// sceneListed is a listing of the scene alone, with its true digest.
func sceneListed(t *testing.T) forgedEntry {
	t.Helper()
	return listing(t, map[string]string{"system.yaml": digestOf(bundleScene)})
}

// sceneEntry is the scene's own entry.
func sceneEntry() forgedEntry {
	return plain("system.yaml", []byte(bundleScene))
}

// A packed bundle reads back file by file, each the bytes packed, and
// Verify reads them all through.
func TestYAZRoundTripReadsEachFile(t *testing.T) {
	doc, err := authoring.DecodeYAZ(reading(packed(t, bundleSource())))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Files) != 2 {
		t.Fatalf("lists %d files, not two", len(doc.Files))
	}
	for key, want := range map[authoring.AssetPath]string{
		"system.yaml": bundleScene, "profiles/fish.yaml": bundleProfile,
	} {
		if got := readAsset(t, doc, key); string(got) != want {
			t.Errorf("%s read back as %q", key, got)
		}
	}
	if err := doc.Verify(); err != nil {
		t.Fatal(err)
	}
}

// countingReader counts the bytes read from the archive under it.
type countingReader struct {
	under io.ReaderAt
	read  int
}

// ReadAt reads from the archive and counts what it read.
func (counting *countingReader) ReadAt(buffer []byte, offset int64) (int, error) {
	count, err := counting.under.ReadAt(buffer, offset)
	counting.read += count
	return count, err
}

// noiseBytes is the size of the incompressible file the laziness test
// packs: a mebibyte, far more than a directory and a document.
const noiseBytes = 1 << 20

// Decoding reads the directory and the document, not the files: a
// mebibyte of noise in the bundle is not read until it is opened.
func TestYAZDecodeLeavesFilesUnread(t *testing.T) {
	noise := make([]byte, noiseBytes)
	random := rand.New(rand.NewChaCha8([32]byte{}))
	for index := range noise {
		noise[index] = byte(random.Uint32())
	}
	source := bundleSource()
	source["noise.bin"] = &fstest.MapFile{Data: noise}
	data := packed(t, source)
	counting := &countingReader{under: bytes.NewReader(data)}
	doc, err := authoring.DecodeYAZ(counting, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if counting.read >= noiseBytes/2 {
		t.Fatalf("decoding read %d of the archive's %d bytes",
			counting.read, len(data))
	}
	if !bytes.Equal(readAsset(t, doc, "noise.bin"), noise) {
		t.Fatal("the noise did not read back")
	}
}

// The same bundle packs to the same bytes: yaz.yaml first, then the
// files in name order, each deflated with one date and mode and no extra
// fields, and no archive comment.
func TestYAZWritingIsDeterministic(t *testing.T) {
	first, second := packed(t, bundleSource()), packed(t, bundleSource())
	if !bytes.Equal(first, second) {
		t.Fatal("the same bundle packed to different bytes")
	}
	reader, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{authoring.DocumentName, "profiles/fish.yaml", "system.yaml"}
	date := time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)
	if len(reader.File) != len(want) || reader.Comment != "" {
		t.Fatalf("%d entries and comment %q", len(reader.File), reader.Comment)
	}
	for index, file := range reader.File {
		if file.Name != want[index] || file.Method != zip.Deflate ||
			len(file.Extra) != 0 || !file.Modified.Equal(date) ||
			file.Mode() != 0o644 {
			t.Errorf("entry %d: %s, method %d, %d extra bytes, %s, %s",
				index, file.Name, file.Method, len(file.Extra),
				file.Modified, file.Mode())
		}
	}
}

// commented is a valid archive with a comment.
func commented(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	if err := writer.SetComment("a comment"); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []forgedEntry{sceneListed(t), sceneEntry()} {
		target, err := writer.CreateHeader(&entry.header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := target.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

// refusals are the archives decoding must refuse, each by name, and a
// word its refusal says.
func refusals(t *testing.T) map[string]struct {
	archive []byte
	says    string
} {
	t.Helper()
	encrypted, method := sceneEntry(), declared("system.yaml", 1)
	encrypted.header.Flags = 0x1
	method.header.Method = 12
	five := map[string]string{}
	var oversized []forgedEntry
	for _, name := range []string{"a.bin", "b.bin", "c.bin", "d.bin", "e.bin"} {
		five[name] = digestOf(name)
		oversized = append(oversized, declared(name, authoring.MaxFileBytes))
	}
	five["system.yaml"] = digestOf(bundleScene)
	good := forge(t, sceneListed(t), sceneEntry())
	return map[string]struct {
		archive []byte
		says    string
	}{
		"path escape":   {forge(t, sceneListed(t), sceneEntry(), plain("../outside.yaml", nil)), "clean"},
		"absolute name": {forge(t, sceneListed(t), sceneEntry(), plain("/system.yaml", nil)), "clean"},
		"unclean name":  {forge(t, sceneListed(t), sceneEntry(), plain("profiles//fish.yaml", nil)), "clean"},
		"dot name":      {forge(t, sceneListed(t), sceneEntry(), plain("./system.yaml", nil)), "clean"},
		"backslash":     {forge(t, sceneListed(t), sceneEntry(), plain(`profiles\fish.yaml`, nil)), "component"},
		"duplicate":     {forge(t, sceneListed(t), sceneEntry(), sceneEntry()), "repeats"},
		"file and directory": {forge(t, sceneListed(t), sceneEntry(),
			plain("system.yaml/", nil)), "repeats"},
		"unimplied directory": {forge(t, sceneListed(t), sceneEntry(), plain("empty/", nil)), "holds no file"},
		"symlink": {forge(t, sceneListed(t), sceneEntry(),
			withMode(plain("link.yaml", []byte("system.yaml")), fs.ModeSymlink|0o777)), "mode"},
		"named pipe": {forge(t, sceneListed(t), sceneEntry(),
			withMode(plain("pipe", nil), fs.ModeNamedPipe|0o644)), "mode"},
		"directory mode without slash": {forge(t, sceneListed(t), sceneEntry(),
			withMode(plain("folder", nil), fs.ModeDir|0o755)), "mode"},
		"encrypted":             {forge(t, sceneListed(t), encrypted), "encrypted"},
		"bzip2 compression":     {forge(t, sceneListed(t), method), "compression"},
		"unlisted file":         {forge(t, sceneListed(t), sceneEntry(), plain("extra.yaml", nil)), "does not list"},
		"listed and absent":     {forge(t, listing(t, map[string]string{"system.yaml": digestOf(bundleScene), "profiles/fish.yaml": digestOf(bundleProfile)}), sceneEntry()), "does not hold"},
		"file through file":     {forge(t, sceneListed(t), sceneEntry(), plain("system.yaml/inner.yaml", nil)), "runs through"},
		"file over its limit":   {forge(t, sceneListed(t), declared("system.yaml", authoring.MaxFileBytes+1)), "limit"},
		"files over the total":  {forge(t, append([]forgedEntry{listing(t, five), sceneEntry()}, oversized...)...), "inflate past"},
		"document over limit":   {forge(t, declared(authoring.DocumentName, authoring.MaxYAMLBytes+1), sceneEntry()), "limit"},
		"no document":           {forge(t, sceneEntry()), "no yaz.yaml"},
		"trailing byte":         {append(bytes.Clone(good), 0), "directory record"},
		"archive comment":       {commented(t), "directory record"},
		"not an archive":        {[]byte(strings.Repeat(valid, 2)), "directory record"},
		"gzip YAML of the past": {[]byte("\x1f\x8b" + strings.Repeat("\x00", 40)), "directory record"},
		"names folded by case": {forge(t, sceneListed(t), sceneEntry(),
			plain("A.vox", nil), plain("a.vox", nil)), "only in case"},
		"document folded by case": {forge(t, sceneListed(t), sceneEntry(),
			plain("YAZ.YAML", nil)), "only in case"},
		"folders folded by case": {forge(t, sceneListed(t), sceneEntry(),
			plain("Voxels/a.vox", nil), plain("voxels/b.vox", nil)), "only in case"},
	}
}

// refusingReader fails the test that reads from it.
type refusingReader struct{ t *testing.T }

// ReadAt fails the test: the archive was to be refused unread.
func (refusing refusingReader) ReadAt([]byte, int64) (int, error) {
	refusing.t.Fatal("read an archive over the cap")
	return 0, io.EOF
}

// An archive over the cap is refused before a byte of it is read.
func TestYAZRefusesAnArchiveOverTheCapUnread(t *testing.T) {
	_, err := authoring.DecodeYAZ(refusingReader{t}, authoring.MaxArchiveBytes+1)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("an archive over the cap gave %v", err)
	}
}

// Decoding refuses every archive it cannot trust, each for its reason.
func TestYAZRefusesWhatItCannotTrust(t *testing.T) {
	for name, refusal := range refusals(t) {
		t.Run(name, func(t *testing.T) {
			_, err := authoring.DecodeYAZ(reading(refusal.archive))
			if err == nil || !strings.Contains(err.Error(), refusal.says) {
				t.Fatalf("wanted a refusal that says %q, got %v",
					refusal.says, err)
			}
		})
	}
}

// the anti-test: an archive that is valid in every one of those ways
// decodes.
// anti-test of TestYAZRefusesWhatItCannotTrust
func TestYAZAcceptsAnImpliedDirectory(t *testing.T) {
	listed := listing(t, map[string]string{
		"system.yaml":        digestOf(bundleScene),
		"profiles/fish.yaml": digestOf(bundleProfile)})
	archive := forge(t, listed, sceneEntry(), plain("profiles/", nil),
		plain("profiles/fish.yaml", []byte(bundleProfile)))
	doc, err := authoring.DecodeYAZ(reading(archive))
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Verify(); err != nil {
		t.Fatal(err)
	}
}

// A listed file is held to its digest and its declared size when it is
// read, not before: the archive decodes, and the read fails.
func TestYAZChecksEachFileAsItIsRead(t *testing.T) {
	wrongDigest := forge(t, listing(t, map[string]string{
		"system.yaml": digestOf("another scene")}), sceneEntry())
	data := []byte(bundleScene)
	short := forgedEntry{header: zip.FileHeader{Name: "system.yaml",
		Method: zip.Store, CRC32: crc32.ChecksumIEEE(data),
		CompressedSize64: uint64(len(data)), UncompressedSize64: uint64(len(data) - 1)},
		data: data, raw: true}
	overlong := forge(t, sceneListed(t), short)
	for name, check := range map[string]struct {
		archive []byte
		refused func(error) bool
	}{
		"digest mismatch": {wrongDigest, func(err error) bool {
			return strings.Contains(err.Error(), "SHA-256 mismatch")
		}},
		"bytes past the declared size": {overlong, func(err error) bool {
			return errors.Is(err, zip.ErrFormat)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := authoring.DecodeYAZ(reading(check.archive))
			if err != nil {
				t.Fatalf("decoding read the file: %v", err)
			}
			file, err := doc.OpenAsset("system.yaml", nil)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if _, err = io.ReadAll(file); err == nil || !check.refused(err) {
				t.Fatalf("the read was not refused for its reason: %v", err)
			}
			if err := doc.Verify(); err == nil {
				t.Fatal("Verify accepted the file")
			}
		})
	}
}

// Encoding holds each file to the digest the document lists: a file that
// changed after it was gathered is refused.
func TestYAZEncodingRefusesAChangedFile(t *testing.T) {
	source := bundleSource()
	doc, _, err := authoring.Gather(source)
	if err != nil {
		t.Fatal(err)
	}
	source["system.yaml"] = &fstest.MapFile{Data: []byte("scene: {name: changed}\n")}
	if err := authoring.EncodeYAZ(io.Discard, doc, source); err == nil {
		t.Fatal("encoded a file that does not match its digest")
	}
	if err := doc.Verify(); err == nil {
		t.Fatal("the gathered document read a changed file")
	}
}
