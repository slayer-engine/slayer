// Package query selects scene payloads from lazily opened vault directories
// before a renderer assembles its world. A world can depend on off-camera
// lights, shadows, secondary paths and fields that bend primary rays.
// Leave a rejection policy empty when those paths cannot be bounded.
package query

import (
	"context"
	"fmt"
	"time"
)

// Role identifies a way in which a payload may contribute to a frame. Multiple
// roles may apply to one object, including primary visibility and shadowing.
type Role uint8

const (
	Primary Role = 1 << iota
	Light
	Shadow
	Secondary
	Global
)

const allRoles = Primary | Light | Shadow | Secondary | Global

// Valid reports whether roles uses only known role bits. Zero is valid.
func (roles Role) Valid() bool { return roles&^allRoles == 0 }

// BoundsAt returns a conservative bound in the camera's world coordinate
// system at the requested scene time. False means the extent is unknown.
type BoundsAt func(time.Duration) (Sphere, bool)

// Summary covers all child payloads at every depth. Its roles are a complete
// union or superset. Its bounds, when known, enclose all those payloads at
// the requested instant.
type Summary struct {
	Roles  Role
	Bounds BoundsAt
}

// Node describes a vault entry without opening its children or loading
// its payload. ID identifies one occurrence in the hierarchy, including
// instances of the same asset at different placements.
type Node struct {
	ID          string
	Roles       Role
	Bounds      BoundsAt
	HasChildren bool
	// Descendants is nil when the child directory has no trusted summary.
	Descendants *Summary
	// OptionalDetail permits the request to omit this payload from the primary
	// view when its projected contribution is small. Independently retained
	// roles still require loading the payload.
	OptionalDetail bool
}

// Source opens one child directory. A caller can adapt any store that can
// supply stable IDs, payload metadata and a lazy listing.
type Source interface {
	Open(context.Context, string) ([]Node, error)
}

// Request describes one scene instant. Empty policies retain all candidates.
//
// A View must conservatively cover every primary ray, including lens and
// pixel sampling. Affects may reject a role only if it can prove the sphere
// does not contribute in that role anywhere in the frame. Global payloads
// are always retained. At is elapsed time relative to the authored scene
// epoch, using the renderer's time.Duration convention. Supply a request
// for each shutter sample or bounds and a view covering the exposure.
//
// OmitDetail can omit optional primary payloads and leaves their child
// traversal and independently required roles intact.
type Request struct {
	At         time.Duration
	View       func(Sphere) Footprint
	Affects    func(Role, Sphere) bool
	OmitDetail func(Node, Footprint) bool
}

// Selection names a payload and all reasons that independently require it.
// These describe staging requirements. The renderer decides how a loaded
// payload participates in tracing.
type Selection struct {
	ID    string
	Roles Role
}

// Plan is returned in source traversal order. Opened lists directories
// opened during selection, even when their entries were all excluded.
type Plan struct {
	Selected []Selection
	Opened   []string
}

// Select traverses root metadata and opens only child directories that may
// contribute. A node's payload and subtree are considered independently.
// If any necessary listing fails, Select returns an error and an empty plan.
func Select(ctx context.Context, source Source, roots []Node, request Request) (Plan, error) {
	var plan Plan
	seen := make(map[string]struct{})
	var visit func([]Node) error
	visit = func(nodes []Node) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, node := range nodes {
			if err := ctx.Err(); err != nil {
				return err
			}
			if node.ID == "" {
				return fmt.Errorf("vault query: entry has an empty ID")
			}
			if _, found := seen[node.ID]; found {
				return fmt.Errorf("vault query: repeated entry %q", node.ID)
			}
			seen[node.ID] = struct{}{}
			if !node.Roles.Valid() {
				return fmt.Errorf("vault query: entry %q has unknown roles", node.ID)
			}
			roles, footprint := request.relevant(node.Roles, node.Bounds)
			if roles&Primary != 0 && node.OptionalDetail && footprint.Known &&
				request.OmitDetail != nil && request.OmitDetail(node, footprint) {
				roles &^= Primary
			}
			if roles != 0 {
				plan.Selected = append(plan.Selected, Selection{ID: node.ID, Roles: roles})
			}
			if !node.HasChildren {
				continue
			}
			if summary := node.Descendants; summary != nil {
				if !summary.Roles.Valid() {
					return fmt.Errorf("vault query: descendants of %q have unknown roles", node.ID)
				}
				roles, _ := request.relevant(summary.Roles, summary.Bounds)
				if roles == 0 {
					continue
				}
			}
			if source == nil {
				return fmt.Errorf("vault query: no source for children of %q", node.ID)
			}
			children, err := source.Open(ctx, node.ID)
			if err != nil {
				return fmt.Errorf("vault query: open %q: %w", node.ID, err)
			}
			plan.Opened = append(plan.Opened, node.ID)
			if err := visit(children); err != nil {
				return err
			}
		}
		return ctx.Err()
	}
	if err := visit(roots); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

// relevant keeps global contributors and filters spatial roles using the supplied bounds.
func (request Request) relevant(roles Role, bounds BoundsAt) (Role, Footprint) {
	var footprint Footprint
	if roles&^Global == 0 || bounds == nil {
		return roles, footprint
	}
	sphere, known := bounds(request.At)
	if !known || !sphere.valid() {
		return roles, footprint
	}
	if roles&Primary != 0 && request.View != nil {
		footprint = request.View(sphere)
		if footprint.Known && !footprint.Intersects {
			roles &^= Primary
		}
	}
	if request.Affects != nil {
		for _, role := range [...]Role{Light, Shadow, Secondary} {
			if roles&role != 0 && !request.Affects(role, sphere) {
				roles &^= role
			}
		}
	}
	return roles, footprint
}
