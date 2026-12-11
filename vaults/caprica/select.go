package caprica

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/query"
)

// Selected identifies the scoped payload, its stored or procedural state,
// its world placement at the requested tick, and the reasons it was loaded.
type Selected struct {
	ID         vaults.ID
	Scope      vaults.Scope
	Key        string
	Payload    Payload
	AtPosition *maths.Vec
	StateTick  time.Duration
	StateFrame vaults.ID
	Procedural bool
	Roles      query.Role
}

// Result is a named catalogue view. An empty Anchor denotes the world root.
// Plan.Opened lists directories expanded by the frame traversal. It omits
// scopes read only to resolve an anchor or explicit dependency. Deferred
// lists directories skipped by traversal even if a dependency needed one
// of their entries.
// InitialMedia carries the authored optical interface for the selected camera.
type Result struct {
	Camera         string
	CameraPosition maths.Vec
	OrbitalPreview bool
	At             time.Duration
	Anchor         vaults.ID
	Payloads       []Selected
	Plan           query.Plan
	Deferred       []vaults.ID
	InitialMedia   []set.Clear
}

// Select resolves a named authoring view and reads only its catalogue scopes.
// A world view leaves fish and flock members for a local view. A local
// view inspects its anchor and descendants, with world-root lights and
// global records kept as dependencies. This catalogue cannot establish a
// complete renderer world.
func (cat *Catalog) Select(ctx context.Context, name string, at time.Duration) (Result, error) {
	return cat.selectAt(ctx, name, at, false)
}

// SelectOrbitalPreview translates explicitly body-attached metadata by
// the native orbit. It preserves the authored world-aligned orientations
// and offsets. It evaluates neither individual fish motion nor rendering.
func (cat *Catalog) SelectOrbitalPreview(ctx context.Context, name string, at time.Duration) (Result, error) {
	return cat.selectAt(ctx, name, at, true)
}

// selectAt resolves a named view and selects its visible entities and dependencies at the sample time.
func (cat *Catalog) selectAt(ctx context.Context, name string, at time.Duration, preview bool) (Result, error) {
	view, exists := cat.cameras[name]
	if !exists {
		return Result{}, fmt.Errorf("caprica: no view %q", name)
	}
	source := viewSource{catalog: cat, preview: preview, local: len(view.Anchor) > 0,
		known: make(map[string]Selected), handles: make(map[vaults.ID]*vaults.Vault), verifiedOrbit: make(map[string]bool)}
	shot, shift, framed, err := cat.scene.FramedWorldShot(view.Name)
	if err != nil {
		return Result{}, err
	}
	if !framed {
		shot, err = cat.scene.Shot(view.Name, nil)
		if err != nil {
			return Result{}, err
		}
	}
	if framed && (preview || at != 0) && cat.scene.CameraUsesOrbitingBody(view.Name) {
		if !preview {
			return Result{}, fmt.Errorf("caprica: view %q uses the authored fixed-epoch attachment", name)
		}
		body := cat.scene.CameraBody(view.Name)
		if err := source.verifyNativeOrbit(ctx, body); err != nil {
			return Result{}, err
		}
		delta, known := cat.attachmentDelta(body, 0, at)
		if !known {
			return Result{}, fmt.Errorf("caprica: view %q has no supported orbital frame", name)
		}
		shift = shift.Sub(delta)
	}

	result := Result{Camera: view.Name, At: at, InitialMedia: shot.InitialMedia(),
		CameraPosition: shot.Eye().Origin.Sub(shift), OrbitalPreview: preview}
	var roots []query.Node
	if source.local {
		var ancestors []query.Node
		var last vaults.Child
		var worldRoot *vaults.Vault
		var parent vaults.ID
		for depth, key := range view.Anchor {
			parent = last.ID
			handle, err := source.handle(ctx, parent)
			if err != nil {
				return Result{}, err
			}
			if parent == "" {
				worldRoot = handle
			}
			child, visible, err := handle.Lookup(ctx, key)
			if err != nil {
				return Result{}, err
			}
			if !visible {
				return Result{}, fmt.Errorf("caprica: view %q has a hidden anchor entry %q", name, key)
			}
			last = child
			if depth < len(view.Anchor)-1 {
				ancestor, err := source.node(child, parent)
				if err != nil {
					return Result{}, err
				}
				ancestor.HasChildren = false
				ancestors = append(ancestors, ancestor)
			}
		}
		root, err := source.node(last, parent)
		if err != nil {
			return Result{}, err
		}
		result.Anchor = last.ID
		roots = append(ancestors, root)
		dependencies, err := source.rootDependencies(ctx, worldRoot, view.Anchor[0])
		if err != nil {
			return Result{}, err
		}
		roots = append(roots, dependencies...)
	} else {
		roots, err = source.Open(ctx, "")
		if err != nil {
			return Result{}, err
		}
	}
	var explicit []query.Node
	for _, key := range view.Dependencies {
		dependency, err := source.dependency(ctx, key)
		if err != nil {
			return Result{}, err
		}
		explicit = append(explicit, dependency)
	}
	request := query.Request{At: at}
	// The underwater view can refract at the tank interface. It retains
	// geometry across its local anchor, regardless of the straight cone.
	if len(result.InitialMedia) == 0 {
		request.View = cat.viewFootprint(shot, shift)
	}
	plan, err := query.Select(ctx, &source, roots, request)
	if err != nil {
		return Result{}, err
	}
	plan.Selected = includeDependencies(plan.Selected, explicit)
	result.Plan = plan
	result.Deferred = source.deferred
	for _, selection := range plan.Selected {
		entry := source.known[selection.ID]
		entry.Roles = selection.Roles
		if source.translates(entry) {
			if err := source.verifyNativeOrbit(ctx, entry.Payload.AttachmentBody); err != nil {
				return Result{}, err
			}
		}
		entry.AtPosition = source.position(entry, at)
		result.Payloads = append(result.Payloads, entry)
	}
	return result, nil
}

// viewFootprint builds a sphere projection for a known film and a pinhole view.
func (cat *Catalog) viewFootprint(shot set.Shot, shift maths.Vec) func(query.Sphere) query.Footprint {
	film, ok := cat.scene.Film()
	_, optics := shot.Optics()
	if !ok || optics {
		return nil
	}
	w, h, _ := film.Size()
	if w < 1 || h < 1 {
		return nil
	}
	lens := shot.Lens()
	if lens.Wide == 0 {
		return nil
	}
	// The tent extends furthest of supported filters. One full pixel
	// past the last centre covers that corner, including its support.
	corner := lens.RayThrough(w-1, h-1, 1, 1, w, h, maths.Band{}).Dir
	space := shot.Eye()
	half := math.Atan2(math.Hypot(corner.X, corner.Y), -corner.Z)
	cone := query.Cone{Origin: space.Origin.Sub(shift), Forward: space.Forward(), HalfAngle: half}
	return cone.Footprint
}

type viewSource struct {
	catalog       *Catalog
	preview       bool
	local         bool
	known         map[string]Selected
	handles       map[vaults.ID]*vaults.Vault
	verifiedOrbit map[string]bool
	deferred      []vaults.ID
}

// Open opens one parent’s Vaults overlay and returns its children as query nodes.
func (source *viewSource) Open(ctx context.Context, id string) ([]query.Node, error) {
	parent := vaults.ID(id)
	handle, err := source.handle(ctx, parent)
	if err != nil {
		return nil, err
	}
	children, err := handle.List(ctx)
	if err != nil {
		return nil, err
	}
	nodes := make([]query.Node, 0, len(children))
	for _, child := range children {
		node, err := source.node(child, parent)
		if err != nil {
			return nil, err
		}
		kind := source.known[node.ID].Payload.Kind
		if node.HasChildren && !source.local && (kind == "school" || kind == "flock") {
			node.HasChildren = false
			source.deferred = append(source.deferred, child.ID)
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// node decodes a child’s payload and converts its selection metadata to a query node.
func (source *viewSource) node(child vaults.Child, parent vaults.ID) (query.Node, error) {
	var payload Payload
	if err := json.Unmarshal(child.State.Value, &payload); err != nil {
		return query.Node{}, fmt.Errorf("decode Caprica payload %q: %w", child.Key, err)
	}
	if payload.Kind == "" {
		return query.Node{}, fmt.Errorf("caprica: payload %q needs a kind", child.Key)
	}
	if !payload.Roles.Valid() {
		return query.Node{}, fmt.Errorf("caprica: payload %q has unknown roles", child.Key)
	}
	id := child.ID
	source.known[string(id)] = Selected{
		ID: id, Scope: source.catalog.scope(parent), Key: child.Key,
		Payload: payload, StateTick: time.Duration(child.State.Epoch), StateFrame: child.State.Frame, Procedural: child.Procedural,
	}
	node := query.Node{ID: string(id), Roles: payload.Roles}
	if payload.Radius != nil && !source.translates(source.known[string(id)]) {
		node.Bounds = func(at time.Duration) (query.Sphere, bool) {
			center := source.position(source.known[string(id)], at)
			if center == nil {
				return query.Sphere{}, false
			}
			return query.Sphere{Center: *center, Radius: *payload.Radius}, true
		}
	}
	node.HasChildren = len(source.catalog.children[id]) > 0
	if generator, exists := source.catalog.generators[id]; exists && generator.spec.Kind == "fish" {
		node.HasChildren = true
	}
	return node, nil
}

// rootDependencies retains directly declared world lights for a local view
// without entering unrelated subtrees.
func (source *viewSource) rootDependencies(ctx context.Context, root *vaults.Vault, anchor string) ([]query.Node, error) {
	children, err := root.List(ctx)
	if err != nil {
		return nil, err
	}
	var dependencies []query.Node
	for _, child := range children {
		if child.Key == anchor {
			continue
		}
		node, err := source.node(child, "")
		if err != nil {
			return nil, err
		}
		node.Roles &= query.Light | query.Global
		if node.Roles != 0 {
			node.HasChildren = false
			dependencies = append(dependencies, node)
		}
	}
	return dependencies, nil
}

// position suppresses world-coordinate claims for stored local coordinates
// and fixed-epoch attachments whose body has advanced to another tick.
func (source *viewSource) position(entry Selected, at time.Duration) *maths.Vec {
	if entry.StateFrame != "" {
		return nil
	}
	if source.translates(entry) {
		delta, known := source.catalog.attachmentDelta(entry.Payload.AttachmentBody, entry.StateTick, at)
		if !known {
			return nil
		}
		position := entry.Payload.Position.Add(delta)
		return &position
	}
	fixed := source.catalog.fixed[entry.ID]
	if entry.Payload.AttachmentBody != "" {
		fixed = source.catalog.orbitingBody(entry.Payload.AttachmentBody)
	}
	if fixed && at != entry.StateTick && entry.Payload.Orbit == nil {
		return nil
	}
	return entry.Payload.positionAt(int64(entry.StateTick), at)
}

// dependency walks the authored ancestor path and resolves a required visible entry.
func (source *viewSource) dependency(ctx context.Context, key string) (query.Node, error) {
	var path []string
	for ancestor := key; ancestor != ""; ancestor = source.catalog.authored[ancestor].Parent {
		path = append(path, ancestor)
	}
	var child vaults.Child
	var parent vaults.ID
	for i := len(path) - 1; i >= 0; i-- {
		part := path[i]
		parent = child.ID
		vault, err := source.handle(ctx, parent)
		if err != nil {
			return query.Node{}, err
		}
		var visible bool
		child, visible, err = vault.Lookup(ctx, part)
		if err != nil {
			return query.Node{}, err
		}
		if !visible {
			return query.Node{}, fmt.Errorf("caprica: view dependency %q has a hidden path entry %q", key, part)
		}
	}
	node, err := source.node(child, parent)
	node.HasChildren = false
	return node, err
}

// handle reuses or opens the overlay for the requested parent.
func (source *viewSource) handle(ctx context.Context, parent vaults.ID) (*vaults.Vault, error) {
	if handle := source.handles[parent]; handle != nil {
		return handle, nil
	}
	handle, err := source.catalog.OpenScope(ctx, parent)
	if err != nil {
		return nil, err
	}
	source.handles[parent] = handle
	return handle, nil
}

// includeDependencies keeps a view's explicit dependencies even when their
// ordinary traversal would defer or exclude them. Resolution has already
// checked the path and loaded only the required scopes.
func includeDependencies(selected []query.Selection, dependencies []query.Node) []query.Selection {
	indices := make(map[string]int, len(selected))
	for index, entry := range selected {
		indices[entry.ID] = index
	}
	for _, node := range dependencies {
		if index, present := indices[node.ID]; present {
			selected[index].Roles |= node.Roles
		} else {
			selected = append(selected, query.Selection{ID: node.ID, Roles: node.Roles})
		}
	}
	return selected
}

// translates identifies fixed body-local placements to shift in the orbital preview.
func (source *viewSource) translates(entry Selected) bool {
	return source.preview && entry.StateFrame == "" && entry.Payload.Orbit == nil &&
		entry.Payload.Position != nil && source.catalog.orbitingBody(entry.Payload.AttachmentBody)
}

// A native preview can use the set's orbit only while the effective world
// contains the same anchor motion. An unchanged pin is equivalent.
func (source *viewSource) verifyNativeOrbit(ctx context.Context, body string) error {
	if source.verifiedOrbit[body] {
		return nil
	}
	var key string
	var definition scopedEntity
	for candidate, entity := range source.catalog.authored {
		if entity.Kind != "planet" || (entity.Selector != body && (entity.Selector != "" || candidate != body)) {
			continue
		}
		if key != "" {
			return fmt.Errorf("caprica: orbital preview has multiple authored anchors for body %q", body)
		}
		key = candidate
		definition = scopedEntity{key: candidate, entity: entity}
	}
	if key == "" {
		return fmt.Errorf("caprica: orbital preview has no authored anchor for body %q", body)
	}
	baseline, err := source.catalog.payload(definition)
	if err != nil {
		return err
	}
	node, err := source.dependency(ctx, key)
	if err != nil {
		return fmt.Errorf("caprica: orbital preview cannot use anchor %q: %w", key, err)
	}
	effective := source.known[node.ID]
	if effective.Payload.Kind != baseline.Kind || baseline.Orbit == nil || effective.Payload.Orbit == nil ||
		*baseline.Orbit != *effective.Payload.Orbit || effective.StateFrame != "" || effective.StateTick != 0 ||
		baseline.Position == nil || effective.Payload.Position == nil || *baseline.Position != *effective.Payload.Position {
		return fmt.Errorf("caprica: orbital preview cannot use changed orbit for anchor %q", key)
	}
	source.verifiedOrbit[body] = true
	return nil
}
