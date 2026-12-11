package gpu

import (
	"crypto/sha256"

	"github.com/slayer-engine/scrith/mesh"
)

// The tree cache keeps slayer's own meshes' trees too. A mesh.Mesh grows
// its tree in package mesh, at its first ray or when the encoder asks for
// it, and that tree is what the CPU walks and what the kernel is packed
// from (skinTree). So keeping it once serves both renderers. The seawall's
// meshes grew about four minutes of trees at every draw before they were
// kept (2026-12-07).
//
// A mesh's key is the hash of its points and faces (package mesh); here
// it is hashed again with this program and meshTreeDomain, so a rebuilt
// program grows afresh, and a mesh's tree is never taken for a packed
// kernel tree kept under the same file.

// meshTreeDomain is what a mesh's key is hashed with, beside the program.
const meshTreeDomain = "mesh.Mesh tree\x00"

var _ mesh.Shelf = (*treeShelf)(nil)

// Look is a mesh's tree kept under its key, or nil; an error where the
// file could not say, or the shelf has stopped using it (mesh.Shelf).
func (kept *treeShelf) Look(key [sha256.Size]byte) ([]byte, error) {
	if stop := kept.stopped(); stop != nil {
		return nil, stop
	}
	return kept.lookAs(kept.meshKey(key))
}

// Store keeps a mesh's tree under its key (mesh.Shelf).
func (kept *treeShelf) Store(key [sha256.Size]byte, packed []byte) error {
	if stop := kept.stopped(); stop != nil {
		return stop
	}
	return kept.storeAs(kept.meshKey(key), packed)
}

// meshKey is a mesh's key as the file keeps it: hashed with the program
// and meshTreeDomain.
func (kept *treeShelf) meshKey(key [sha256.Size]byte) programKey {
	hash := sha256.New()
	hash.Write(kept.program[:])
	hash.Write([]byte(meshTreeDomain))
	hash.Write(key[:])
	var made programKey
	hash.Sum(made[:firstPlace])
	return made
}
