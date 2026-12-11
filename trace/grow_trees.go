package trace

import (
	"runtime"

	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// growTrees grows, or takes from the tree cache, the tree of every one of
// slayer's meshes a picture places, on every processor at once, before the
// first ray asks for one.
//
// A mesh's tree is otherwise made at its first ray, one goroutine to a
// mesh, while every worker whose ray meets that mesh waits for it. Paint
// capture is the first thing to send rays, so on the seawall it waited
// out every mesh's tree in turn: about 13 of its 27 seconds with every
// tree in the cache (2026-12-07). The gpu grows its trees the same way
// before it encodes a world (gpu.growTrees).
func growTrees(things []placedThing) {
	seen := map[*mesh.Mesh]bool{}
	var wanted []*mesh.Mesh
	want := func(made *mesh.Mesh) {
		if !seen[made] {
			wanted = append(wanted, made)
		}
		seen[made] = true
	}
	for _, placed := range things {
		switch made := placed.thing.Shape.(type) {
		case *mesh.Mesh:
			want(made)
		case *shape.MeshGroup:
			for _, member := range made.Members() {
				if skin, ok := member.Mesh.(*mesh.Mesh); ok {
					want(skin)
				}
			}
		}
	}
	mesh.GrowAll(wanted, max(fewestWorker, runtime.GOMAXPROCS(0)))
}
