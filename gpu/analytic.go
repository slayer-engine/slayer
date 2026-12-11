package gpu

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
)

// The analytic tree: one box tree over every sphere's box in the world,
// which the kernel walks front to back for the nearest of them, and for any
// of them on the way to a lamp, where it once tried each in a loop. Its
// nodes are written after the meshes' in the tops buffer, as the kernel's
// Node, so no buffer is added to the kernel's inputs; the header's
// analytic field says where they begin.
//
// A leaf holds one sphere: its info is the index in the spheres and a
// count of one. A plane has no box, nor has anything whose box is not
// finite, so those stand as leaves before the tree's nodes, which the
// kernel tries one by one, and which are few.

// analyticMargin is how far a box is grown past what it holds, as a share
// of its radius, and analyticReach as a share of its place's furthest
// coordinate. The kernel works in float32, whose rounding at a distant
// place is wider than a thin shape's edge, and a box that cut off a hit
// the loop would have found would change the picture.
const (
	analyticMargin = 1e-4
	analyticReach  = 1e-6
)

// analyticItem is one sphere that the tree is to hold: its index among the
// spheres, its box, and whether it has none.
type analyticItem struct {
	index int
	box   strategies.TreeBox
	loose bool
}

// analyticPlace is where the analytic nodes stand in the tops buffer: the
// first, how many loose leaves come first, and how many nodes follow them.
type analyticPlace struct {
	first, loose, nodes int
}

// boundSphere records the sphere about to be appended, of a radius in the
// world, with a centre.
func (encoded *scene) boundSphere(centre maths.Vec, radius float64) {
	box, ok := boxAround(centre, math.Abs(radius))
	encoded.analytic = append(encoded.analytic, analyticItem{
		index: encoded.counts.spheres, box: box, loose: !ok})
}

// boundPlane records the plane about to be appended, which has no box.
func (encoded *scene) boundPlane() {
	encoded.analytic = append(encoded.analytic, analyticItem{
		index: encoded.counts.spheres, loose: true})
}

// fits is whether a number is finite and within what the kernel's
// float32 holds. the kernel is built with fast maths, where an infinity
// or a nan gives no defined answer, so neither may reach it.
func fits(number float64) bool {
	return math.Abs(number) <= math.MaxFloat32
}

// boxAround is the box of a ball, grown by the margins, and whether it is
// finite, which is whether it is a box at all.
func boxAround(centre maths.Vec, radius float64) (strategies.TreeBox, bool) {
	at := [3]float64{centre.X, centre.Y, centre.Z}
	farthest := 0.0
	for _, number := range at {
		farthest = max(farthest, math.Abs(number))
	}
	grown := radius + radius*analyticMargin + farthest*analyticReach
	var box strategies.TreeBox
	for axis, number := range at {
		box.Low[axis], box.High[axis] = number-grown, number+grown
	}
	for axis := range at {
		if !fits(box.Low[axis]) || !fits(box.High[axis]) {
			return strategies.TreeBox{}, false
		}
	}
	return box, true
}

// analyticTree writes the analytic nodes after the meshes' in the tops
// buffer and says where they went. It is called once the standings' tree
// is written and every sphere is recorded. A world with none writes
// nothing and leaves the place empty, which the kernel reads as no work
// at all.
func (encoded *scene) analyticTree() error {
	var loose, tight []analyticItem
	var boxes []strategies.TreeBox
	for _, item := range encoded.analytic {
		if item.loose {
			loose = append(loose, item)
			continue
		}
		tight = append(tight, item)
		boxes = append(boxes, item.box)
	}
	if len(loose)+len(tight) == 0 {
		return nil
	}
	var tree strategies.BoxTree
	if len(boxes) > 0 {
		var err error
		if tree, err = strategies.BuildBoxTree(boxes, treeStack); err != nil {
			return err
		}
	}
	first := encoded.counts.tops
	encoded.tops.reserveWords((len(loose) + len(tree.Nodes)) *
		nodeStruct.size())
	for _, item := range loose {
		encoded.analyticLeaf(item, strategies.TreeBox{})
	}
	base := first + len(loose)
	for _, branch := range tree.Nodes {
		if branch.IsLeaf() {
			encoded.analyticLeaf(tight[branch.First], strategies.TreeBox{
				Low: branch.Low, High: branch.High})
			continue
		}
		encoded.tops.row(nodeStruct, values{
			"low": branch.Low[:], "high": branch.High[:],
			"info": wholes(base+int(branch.First), 0)})
	}
	encoded.analyticAt = analyticPlace{first: first, loose: len(loose),
		nodes: len(tree.Nodes)}
	return nil
}

// analyticLeaf writes one leaf: its box, the index of the sphere it holds,
// and a count of one.
func (encoded *scene) analyticLeaf(item analyticItem, box strategies.TreeBox) {
	encoded.tops.row(nodeStruct, values{
		"low": box.Low[:], "high": box.High[:],
		"info": wholes(item.index, 1)})
}
