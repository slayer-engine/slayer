package gpu

import (
	"encoding/binary"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// topsRow is one node of the tops buffer: its low and high corners and its
// info, as ints.
type topsRow struct {
	low, high [3]float32
	info      [4]int32
}

// topsRows reads every node of a tops buffer, as the kernel's Node is laid
// out: low, high and info, four words each.
func topsRows(t *testing.T, tops packer) []topsRow {
	t.Helper()
	const words = 12
	if len(tops.bytes)%(words*4) != 0 {
		t.Fatalf("tops is %d bytes, not whole nodes", len(tops.bytes))
	}
	word := func(at int) uint32 {
		return binary.LittleEndian.Uint32(tops.bytes[at*4:])
	}
	rows := make([]topsRow, len(tops.bytes)/(words*4))
	for index := range rows {
		first := index * words
		for axis := range 3 {
			rows[index].low[axis] = math.Float32frombits(word(first + axis))
			rows[index].high[axis] = math.Float32frombits(word(first + 4 + axis))
		}
		for number := range 4 {
			rows[index].info[number] = int32(word(first + 8 + number))
		}
	}
	return rows
}

// sphereAt is a plain sphere at a place along x.
func sphereAt(encoded *scene, along float64) {
	placed := maths.NewSubspace(maths.V(along, 0, 0), maths.Identity, 1)
	encoded.sphere(placed,
		1, 0, false)
}

// TestAnalyticTreeNamesEverythingOnce checks that every sphere is the one
// leaf of the tree, planes stand before the tree, and every branch's
// children are inside the nodes written.
func TestAnalyticTreeNamesEverythingOnce(t *testing.T) {
	const spheres = 40
	encoded := newScene()
	for index := range spheres {
		sphereAt(encoded, float64(index)*10)
	}
	placed := maths.NewSubspace(maths.V(0, -1, 0), maths.Identity, 1)
	encoded.plane(placed,
		0, false)
	if err := encoded.analyticTree(); err != nil {
		t.Fatal(err)
	}
	place := encoded.analyticAt
	rows := topsRows(t, encoded.tops)
	if place.loose != 1 || place.nodes != 2*spheres-1 ||
		len(rows) != place.first+place.loose+place.nodes {
		t.Fatalf("place %+v for %d rows", place, len(rows))
	}
	seen := map[int32]int{}
	for index, row := range rows[place.first:] {
		leaf := row.info[1] != 0
		if leaf {
			seen[row.info[0]]++
			continue
		}
		next := int(row.info[0])
		if index < place.loose || next < place.first+place.loose ||
			next+1 >= len(rows) {
			t.Fatalf("node %d names children at %d", index, next)
		}
	}
	for index := range int32(spheres + 1) {
		if seen[index] != 1 {
			t.Errorf("sphere %d is in %d leaves", index, seen[index])
		}
	}
}

// TestAnalyticTreeFollowsTheMeshNodes checks the nodes are written after
// whatever the tops already hold, and the place says where.
func TestAnalyticTreeFollowsTheMeshNodes(t *testing.T) {
	encoded := newScene()
	for range 2 {
		encoded.tops.row(nodeStruct, values{"low": {0}, "high": {0},
			"info": {0, 0}})
	}
	encoded.counts.tops = 2
	sphereAt(encoded, 5)
	if err := encoded.analyticTree(); err != nil {
		t.Fatal(err)
	}
	if encoded.analyticAt.first != 2 || len(topsRows(t, encoded.tops)) != 3 {
		t.Fatalf("place %+v", encoded.analyticAt)
	}
}

// TestAnalyticTreeOfNothingWritesNothing is the anti-test: a world with no
// spheres adds no node and leaves the place nought, which the kernel reads
// as no work.
func TestAnalyticTreeOfNothingWritesNothing(t *testing.T) {
	encoded := newScene()
	if err := encoded.analyticTree(); err != nil {
		t.Fatal(err)
	}
	if len(encoded.tops.bytes) != 0 || encoded.analyticAt != (analyticPlace{}) {
		t.Fatalf("an empty world wrote %d bytes, place %+v",
			len(encoded.tops.bytes), encoded.analyticAt)
	}
}

// TestAnalyticTreeOfPlanesAloneHasNoTree checks that planes alone stand
// loose, with no nodes after them to walk.
func TestAnalyticTreeOfPlanesAloneHasNoTree(t *testing.T) {
	encoded := newScene()
	placed := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	encoded.plane(placed, 0,
		false)
	if err := encoded.analyticTree(); err != nil {
		t.Fatal(err)
	}
	if encoded.analyticAt.loose != 1 || encoded.analyticAt.nodes != 0 {
		t.Fatalf("place %+v", encoded.analyticAt)
	}
}

// TestAnalyticSphereOfNoFiniteBoxStandsLoose checks that a sphere whose box
// is not within a float32 is tried each time and not put in the tree.
func TestAnalyticSphereOfNoFiniteBoxStandsLoose(t *testing.T) {
	encoded := newScene()
	placed := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	encoded.sphere(placed,
		math.MaxFloat64, 0, false)
	sphereAt(encoded, 3)
	if err := encoded.analyticTree(); err != nil {
		t.Fatal(err)
	}
	if encoded.analyticAt.loose != 1 || encoded.analyticAt.nodes != 1 {
		t.Fatalf("place %+v", encoded.analyticAt)
	}
}

// TestAnalyticBoxIsGrownAtADistantPlace checks the margin: a unit sphere
// six thousand kilometres out is boxed wider than float32 rounds there.
func TestAnalyticBoxIsGrownAtADistantPlace(t *testing.T) {
	const out = 6e6
	box, ok := boxAround(maths.V(out, 0, 0), 1)
	if !ok {
		t.Fatal("a sphere out there has a box")
	}
	if out-box.Low[0] < 1+out*analyticReach*0.99 ||
		box.High[0]-out < 1+out*analyticReach*0.99 {
		t.Fatalf("box %+v is no wider than float32 at %g", box, out)
	}
}

// TestAnalyticWalksAreTheKernels checks the walks the kernel's source
// names are the ones it has.
func TestAnalyticWalksAreTheKernels(t *testing.T) {
	source, err := os.ReadFile("trace.metal")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"walk_nearest = 0;", "walk_shadow = 1;", "walk_moonlit = 2;"} {
		if !strings.Contains(string(source), line) {
			t.Errorf("trace.metal lacks %q", line)
		}
	}
}

// sceneBufferNames is the scene's buffers by the name the kernels give
// them, in the order scene.inputs binds them. Slot 8 is bound empty.
var sceneBufferNames = []string{"header", "spheres", "triangles", "nodes",
	"materials", "lamps", "volumes", "baked", "unread", "instances", "tops",
	"sky", "bends", "rays", "boxes", "fields", "heights"}

// bufferSlot is one argument of a kernel: its name and its buffer number.
var bufferSlot = regexp.MustCompile(`(\w+) \[\[buffer\((\d+)\)\]\]`)

// TestKernelBuffersAreTheScenesInputs checks that the scene's buffers, by
// number, are the ones the kernels name, and that the kernels bind no
// buffer for trees. A tree buffer would need a slot in the list, and so
// would show here.
func TestKernelBuffersAreTheScenesInputs(t *testing.T) {
	if got := len(newScene().inputs()); got != len(sceneBufferNames) {
		t.Fatalf("the scene binds %d buffers, the list has %d", got,
			len(sceneBufferNames))
	}
	for _, name := range []string{"trace.metal", "field.metal"} {
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		bound := map[string]bool{}
		for _, found := range bufferSlot.FindAllStringSubmatch(
			string(source), -1) {
			bound[found[2]+" "+found[1]] = true
			if strings.Contains(strings.ToLower(found[1]), "tree") {
				t.Errorf("%s binds %q at %s", name, found[1], found[2])
			}
		}
		for number, buffer := range sceneBufferNames {
			if !bound[strconv.Itoa(number)+" "+buffer] {
				t.Errorf("%s does not bind %q at %d", name, buffer, number)
			}
		}
	}
}

// TestKernelBufferListWouldCatchATree is the anti-test: a kernel that
// bound a tree buffer in slot 8 is seen by the pattern and the list.
func TestKernelBufferListWouldCatchATree(t *testing.T) {
	line := "device const Tree *trees [[buffer(8)]],"
	found := bufferSlot.FindStringSubmatch(line)
	if found == nil || found[1] != "trees" || found[2] != "8" {
		t.Fatalf("the pattern read %q from %q", found, line)
	}
	if found[1] == sceneBufferNames[8] {
		t.Fatal("slot 8 is already named for a tree")
	}
}
