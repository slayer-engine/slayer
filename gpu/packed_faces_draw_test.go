//go:build draw

package gpu

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// packedFace is a face as the scene packed it for the kernel: its corners,
// its bend's place among the bends or -1 for a face shaded flat, and for a
// face shaded smooth the corners' normals and whether it is unlifted. The
// scene's own faces slice holds faces only for the low-retention trial
// (SLAYER_LOW_RETENTION); a draw packs each tree's faces straight from the
// tree, so what a test says about faces is said of these.
type packedFace struct {
	corners  [3]maths.Vec
	bend     int
	normals  [3]maths.Vec
	unlifted bool
}

// packedFaceCount is how many faces the scene has packed.
func packedFaceCount(encoded *scene) int {
	return len(encoded.triangles.bytes) / triangleStruct.size()
}

// packedNumbers reads count float32s from a packed buffer at a byte offset.
func packedNumbers(bytes []byte, at, count int) []float64 {
	numbers := make([]float64, count)
	for index := range numbers {
		bits := binary.LittleEndian.Uint32(bytes[at+4*index:])
		numbers[index] = float64(math.Float32frombits(bits))
	}
	return numbers
}

// packedFaceAt is the scene's index'th packed face.
func packedFaceAt(t *testing.T, encoded *scene, index int) packedFace {
	t.Helper()
	if index < 0 || index >= packedFaceCount(encoded) {
		t.Fatalf("face %d of %d packed", index, packedFaceCount(encoded))
	}
	row := packedNumbers(encoded.triangles.bytes, index*triangleStruct.size(), 12)
	face := packedFace{bend: -1}
	for corner := range 3 {
		face.corners[corner] = maths.V(row[4*corner], row[4*corner+1], row[4*corner+2])
	}
	if row[3] != -1 {
		face.bend = int(math.Float32bits(float32(row[3])) - bendBias)
		bend := packedNumbers(encoded.bends.bytes, face.bend*bendStruct.size(), 12)
		for corner := range 3 {
			face.normals[corner] = maths.V(bend[4*corner], bend[4*corner+1], bend[4*corner+2])
		}
		face.unlifted = bend[3] != 0
	}
	return face
}

// laneOf is where a named field of a struct starts, in bytes, as the
// kernel strides it, so a test says "the lighting lane" and not a number
// that goes stale when a field is added before it.
func laneOf(made structure, name string) int {
	for index, one := range made.fields {
		if one.name == name {
			return index * 16
		}
	}
	panic("gpu: " + made.name + " has no field " + name)
}

// foliageKind is the named kind a foliage test draws. The coast redwood and
// the giant sequoia were retired as factory kinds (manufacture/scavenged_models.go:
// retired labels are private to the default cluster's draw), and are now
// species of the conifer book: the embedded book, read as a scene's recipe
// reads it, gives the same trees, and a name with "-shoot" gives the shoot.
// Any other name is a factory kind.
func foliageKind(t *testing.T, name string) manufacture.Kind {
	t.Helper()
	species, shoot := strings.CutSuffix(name, "-shoot")
	if species != "coast-redwood" && species != "giant-sequoia" {
		row, err := manufacture.KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	file, raw, err := manufacture.EmbeddedPlantBook("conifer")
	if err != nil {
		t.Fatal(err)
	}
	book, err := manufacture.ReadConiferProfiles(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	build := book.NewConifer
	if shoot {
		build = book.NewConiferShoot
	}
	row, err := build(species)
	if err != nil {
		t.Fatal(err)
	}
	return row
}
