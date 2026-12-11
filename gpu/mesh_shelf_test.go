package gpu

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// meshShelfIn is a cache in a fresh file, as one program.
func meshShelfIn(t *testing.T, program byte) *treeShelf {
	t.Helper()
	return &treeShelf{path: filepath.Join(t.TempDir(), "trees.bolt"),
		program: programKey{program}, wait: lockWait,
		touched: map[programKey]bool{}}
}

// shelfGrid is a mesh of cells by cells squares, two faces each, enough
// faces for package mesh to keep its tree.
func shelfGrid(t *testing.T, cells int) *mesh.Mesh {
	t.Helper()
	var points []maths.Vec
	for row := range cells + 1 {
		for column := range cells + 1 {
			points = append(points, maths.V(float64(column), float64(row),
				float64((row*column)%7)))
		}
	}
	var faces [][3]int
	stride := cells + 1
	for row := range cells {
		for column := range cells {
			low := row*stride + column
			faces = append(faces, [3]int{low, low + 1, low + stride},
				[3]int{low + 1, low + stride + 1, low + stride})
		}
	}
	made, err := mesh.New(points, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func TestAMeshTreeStoredIsTheTreeLookedFor(t *testing.T) {
	kept := meshShelfIn(t, 1)
	key := sha256.Sum256([]byte("a mesh"))
	if got, err := kept.Look(key); got != nil || err != nil {
		t.Fatalf("an empty shelf gave %d bytes, %v", len(got), err)
	}
	want := []byte("a packed tree")
	if err := kept.Store(key, want); err != nil {
		t.Fatal(err)
	}
	got, err := kept.Look(key)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("looked and found %q, %v", got, err)
	}
}

func TestAMeshKeyIsTheProgramsAndNeverAKernelTreesKey(t *testing.T) {
	key := sha256.Sum256([]byte("a mesh"))
	one, other := meshShelfIn(t, 1), meshShelfIn(t, 2)
	if one.meshKey(key) == other.meshKey(key) {
		t.Fatal("two programs keep a mesh's tree under one key")
	}
	if one.meshKey(key) == key {
		t.Fatal("the program was not folded into the key")
	}
	if err := one.Store(key, []byte("tree")); err != nil {
		t.Fatal(err)
	}
	if got, err := one.look(key); got != nil || err != nil {
		t.Fatalf("the mesh's key, unhashed, found %q, %v", got, err)
	}
}

func TestAStoppedShelfGivesItsReasonToAMesh(t *testing.T) {
	kept := meshShelfIn(t, 1)
	held := errors.New("held by another process")
	kept.halt(held)
	key := sha256.Sum256([]byte("a mesh"))
	if _, err := kept.Look(key); !errors.Is(err, held) {
		t.Fatalf("look gave %v", err)
	}
	if err := kept.Store(key, []byte("tree")); !errors.Is(err, held) {
		t.Fatalf("store gave %v", err)
	}
}

func TestCacheTreesKeepsSlayersMeshTreesAndOffStopsIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trees.bolt")
	if err := CacheTrees(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = CacheTrees("") })
	const cells = 64 // 8,192 faces, past the fewest mesh keeps a tree for
	first := shelfGrid(t, cells)
	first.TreeSize()
	if tally := mesh.TreesKept(); tally.Grown != 1 || tally.Failed != 0 {
		t.Fatalf("the first mesh: %v", tally)
	}
	again := shelfGrid(t, cells)
	if again.TreeSize() != first.TreeSize() {
		t.Fatal("the kept tree is not the grown one's size")
	}
	if tally := mesh.TreesKept(); tally.Kept != 1 {
		t.Fatalf("the same mesh again: %v", tally)
	}
	if err := CacheTrees(""); err != nil {
		t.Fatal(err)
	}
	shelfGrid(t, cells).TreeSize()
	if mesh.TreesKept().Used() {
		t.Fatal("trees were kept with the cache off")
	}
}
