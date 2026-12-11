package job

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"

	"github.com/slayer-engine/slayer/set"
)

// StillOf is the least job of a set file: a still of it, with every
// value left to the set and the scene's defaults, as `slayer draw` makes
// of a set file given in place of a job. It names no job file, so File
// says nothing, and its outputs are the verb's to choose. It is checked
// as a job read from a file is.
func StillOf(set string) (Job, error) {
	if set == "" {
		return Job{}, refusal{errors.New("a still of a set needs " +
			"the set file; none was given")}
	}
	absolute, err := filepath.Abs(set)
	if err != nil {
		return Job{}, err
	}
	wire := document{Schema: schemaName,
		Scene: sceneWire{Set: absolute}}
	// the marshalling cannot fail: the document is two strings
	raw, _ := json.Marshal(wire)
	from := source{name: set + ", as a still",
		base: filepath.Dir(absolute)}
	return admitted(from, raw)
}

// StillFrom is a still of the set bytes at path. Relative references are
// resolved from path, and the parsed set and its decoded source digests are
// retained; the file itself is never written.
func StillFrom(path string, raw []byte) (Job, error) {
	if path == "" {
		return Job{}, refusal{errors.New("a still of a set needs the set file; none was given")}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return Job{}, err
	}
	read, err := set.Read(absolute, raw)
	if err != nil {
		return Job{}, err
	}
	return stillFromSet(absolute, path, read, raw, nil)
}

// StillFromBundle lifts a checked embedded set to a still. It freezes the
// exact containing document and identifies both it and the assets read.
func StillFromBundle(reference string, read set.Set, source, bundle []byte) (Job, error) {
	if reference == "" || len(bundle) == 0 {
		return Job{}, refusal{errors.New("a still of a bundled set needs a document and its path")}
	}
	absolute, err := filepath.Abs(reference)
	if err != nil {
		return Job{}, err
	}
	return stillFromSet(absolute, reference, read, source, bundle)
}

// stillFromSet builds a still job and its content identity from a checked set or bundle.
func stillFromSet(absolute, path string, read set.Set, raw, bundle []byte) (Job, error) {
	inputs := &digested{paths: map[string]string{inputSet: absolute}}
	retained, err := freezeSet(read, raw, inputs, bundle != nil)
	if err != nil {
		return Job{}, err
	}
	if bundle != nil {
		delete(inputs.paths, inputSet)
		inputs.paths[inputBundle] = absolute
		sum := sha256.Sum256(bundle)
		inputs.fixed[inputBundle] = hex.EncodeToString(sum[:])
		retained.bundle = slices.Clone(bundle)
	}
	wire := document{Schema: schemaName, Scene: sceneWire{Set: absolute}}
	encoded, _ := json.Marshal(wire)
	from := source{name: path + ", as a still", base: filepath.Dir(absolute), inputs: inputs, imported: retained}
	return admitted(from, encoded)
}
