package named

import (
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Pick the highest actual slab at the authored fissure; the loose layers
// overlap. Their placements have different scales.
func reefVentMouth(rocks []*thing.Thing) (maths.Vec, error) {
	ray := maths.NewRay(maths.V(185.2, 0, 254.4), maths.Up.Neg())
	var mouth maths.Vec
	found := false
	for _, rock := range rocks {
		solid, ok := rock.Shape.(shape.Hitter)
		if !ok {
			continue
		}
		pose := rock.At(0)
		local := pose.RayIn(ray)
		depth, hit := solid.Hit(local, 0, math.Inf(1))
		if !hit {
			continue
		}
		point := pose.Out(local.Point(depth))
		if !found || point.Y > mouth.Y {
			mouth, found = point, true
		}
	}
	if !found {
		return maths.Vec{}, fmt.Errorf("reef vent fissure misses authored outcrop")
	}
	return mouth, nil
}

// stageReefVent adds the animated hydrothermal bubble plume over the outcrop mouth.
func stageReefVent(rocks []*thing.Thing, vegetation shelfMover) (shelfMover, error) {
	mouth, err := reefVentMouth(rocks)
	if err != nil {
		return nil, err
	}
	kind, err := manufacture.KindNamed(manufacture.BubblesKind)
	if err != nil {
		return nil, err
	}
	sample, err := manufacture.PrepareDeformation(kind, manufacture.Sow(719), "quick")
	if err != nil {
		return nil, err
	}
	glints := &thing.Material{Name: "opaque vent highlights", Colour: maths.RGB(.64, .78, .81), Gloss: 1, Index: 1.45, Satin: .12}
	return func(at time.Duration) ([]thing.Thing, error) {
		plants, err := vegetation(at)
		if err != nil {
			return nil, err
		}
		made, err := sample(at)
		if err != nil {
			return nil, err
		}
		parts, err := made.Things(maths.NewSubspace(mouth, maths.Identity, 1))
		if err != nil {
			return nil, err
		}
		for i := range parts {
			group, ok := parts[i].Shape.(*shape.MeshGroup)
			if !ok {
				return nil, fmt.Errorf("reef vent requires instanced bubble meshes")
			}
			members := group.Members()
			for j := range members {
				p := &members[j].Space
				p.Origin.X -= .07 * p.Origin.Y
				p.Scale *= 4 // Radius only. The source height and rise clock stay in metres and seconds.
			}
			parts[i].Shape, err = shape.NewMeshGroup(members)
			if err != nil {
				return nil, err
			}
			parts[i].Material = glints
		}
		return append(plants, parts...), nil
	}, nil
}
