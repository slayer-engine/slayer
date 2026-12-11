package authoring

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/slayer/vaults"
)

// ConstructionVersion identifies the scoped construction document format.
const ConstructionVersion = 2

// Construction is an authored catalogue, independent of scene assets and rendering.
type Construction struct {
	Version   int                         `yaml:"version"`
	World     string                      `yaml:"world"`
	Epoch     Epoch                       `yaml:"epoch"`
	Entities  map[EntityPath]ScopedEntity `yaml:"entities"`
	Relations map[string]Relation         `yaml:"relations,omitempty"`
	Recipes   map[string]Recipe           `yaml:"recipes,omitempty"`
	Pins      map[string]EntityPath       `yaml:"pins,omitempty"`
	Views     map[string]ViewIntent       `yaml:"views,omitempty"`
}

// Epoch names tick zero and the unit of its signed scene ticks.
type Epoch struct {
	Label    string `yaml:"label"`
	TickUnit string `yaml:"tick-unit"`
}

// EntityPath is a root-relative sequence of slash-separated member keys.
// The empty path addresses the implicit world root.
type EntityPath string

// ScopedEntity is a named member of the scope indicated by its path prefix.
// Placement and asset status record authoring notes.
type ScopedEntity struct {
	Kind        string       `yaml:"kind"`
	Scale       vaults.Scale `yaml:"scale"`
	Label       string       `yaml:"label,omitempty"`
	Placement   string       `yaml:"placement,omitempty"`
	AssetStatus string       `yaml:"asset-status,omitempty"`
}

// RelationKind identifies a relationship independent of containment.
type RelationKind string

const (
	RelationWormhole          RelationKind = "wormhole"
	RelationReferenceDistance RelationKind = "reference-distance"
)

// DistanceUnit identifies the unit of a reference measurement.
type DistanceUnit string

const DistanceLightYears DistanceUnit = "light-year"

// Distance records an authored measurement.
type Distance struct {
	Value float64      `yaml:"value"`
	Unit  DistanceUnit `yaml:"unit"`
}

// Relation connects two declared entities. Distance is reference information
// and implies no coordinates, direction, or traversal model.
type Relation struct {
	Kind     RelationKind `yaml:"kind"`
	From     EntityPath   `yaml:"from"`
	To       EntityPath   `yaml:"to"`
	Distance *Distance    `yaml:"distance,omitempty"`
	Evidence string       `yaml:"evidence,omitempty"`
}

// Recipe records a generator declaration; decoding never runs it. Its named
// scope and implementation version determine the seed unless Seed is supplied.
type Recipe struct {
	Kind       string            `yaml:"kind"`
	Version    string            `yaml:"version"`
	Parent     EntityPath        `yaml:"parent,omitempty"`
	Seed       *uint64           `yaml:"seed,omitempty"`
	Count      *uint32           `yaml:"count,omitempty"`
	Parameters map[string]string `yaml:"parameters,omitempty"`
}

// LightPath names the propagation route requested by a pointing intent.
type LightPath string

const (
	LightPathDirect   LightPath = "direct"
	LightPathWormhole LightPath = "wormhole"
)

// ViewIntent describes an authored viewpoint at a scene tick. Placement is an
// authoring note. The anchor and dependencies reference catalogue entities.
type ViewIntent struct {
	Anchor       EntityPath       `yaml:"anchor"`
	Target       EntityPath       `yaml:"target,omitempty"`
	LightPath    LightPath        `yaml:"light-path,omitempty"`
	Dependencies []EntityPath     `yaml:"dependencies,omitempty"`
	Description  string           `yaml:"description,omitempty"`
	Placement    string           `yaml:"placement,omitempty"`
	Tick         vaults.SceneTick `yaml:"tick"`
}

// valid checks the syntax and component count of an authored entity path.
func (p EntityPath) valid() bool {
	parts := strings.Split(string(p), "/")
	if len(parts) > 64 {
		return false
	}
	for _, part := range parts {
		if !identifier.MatchString(part) {
			return false
		}
	}
	return true
}

// EntityID resolves a declared path to Vaults' world/parent/member identity.
func (d Construction) EntityID(path EntityPath) (vaults.ID, bool) {
	if !path.valid() {
		return "", false
	}
	var id vaults.ID
	var prefix EntityPath
	for i, part := range strings.Split(string(path), "/") {
		if i != 0 {
			prefix += "/"
		}
		prefix += EntityPath(part)
		if _, ok := d.Entities[prefix]; !ok {
			return "", false
		}
		id = vaults.Identify(vaults.Scope{World: d.World, Parent: id}, part)
	}
	return id, true
}

// RecipeSeed resolves a named recipe's explicit or derived seed.
func (d Construction) RecipeSeed(name string) (uint64, bool) {
	recipe, ok := d.Recipes[name]
	if !ok {
		return 0, false
	}
	scope := vaults.Scope{World: d.World}
	if recipe.Parent != "" {
		scope.Parent, ok = d.EntityID(recipe.Parent)
		if !ok {
			return 0, false
		}
	}
	if recipe.Seed != nil {
		return *recipe.Seed, true
	}
	return vaults.GeneratorSeed(scope, name, recipe.Version), true
}

// declares reports whether the construction defines the entity at this path.
func (d Construction) declares(path EntityPath) bool {
	_, ok := d.Entities[path]
	return ok
}

// Validate checks the document's metadata and references without running recipes.
func (d Construction) Validate() error {
	if d.Version != ConstructionVersion {
		return fmt.Errorf("construction version must be %d, got %d", ConstructionVersion, d.Version)
	}
	if !identifier.MatchString(d.World) {
		return fmt.Errorf("invalid world identifier %q", d.World)
	}
	if strings.TrimSpace(d.Epoch.Label) == "" || !identifier.MatchString(d.Epoch.TickUnit) {
		return fmt.Errorf("epoch requires a label and tick unit")
	}
	if len(d.Entities) == 0 {
		return fmt.Errorf("at least one entity is required")
	}
	if len(d.Entities) > maxRecords || len(d.Relations) > maxRecords || len(d.Recipes) > maxRecords ||
		len(d.Pins) > maxRecords || len(d.Views) > maxRecords {
		return fmt.Errorf("a record group exceeds %d entries", maxRecords)
	}
	for _, path := range slices.Sorted(maps.Keys(d.Entities)) {
		entity := d.Entities[path]
		rank, validScale := entity.Scale.Rank()
		if !path.valid() || !identifier.MatchString(entity.Kind) || !validScale {
			return fmt.Errorf("entity %q needs a valid path, kind and scale", path)
		}
		if last := strings.LastIndexByte(string(path), '/'); last >= 0 {
			parent, ok := d.Entities[path[:last]]
			if !ok {
				return fmt.Errorf("entity %q refers to unknown parent %q", path, path[:last])
			}
			if parentRank, ok := parent.Scale.Rank(); ok && rank < parentRank {
				return fmt.Errorf("entity %q has a broader scale than parent %q", path, path[:last])
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.Relations)) {
		relation := d.Relations[name]
		if err := d.validateRelation(name, relation); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.Recipes)) {
		recipe := d.Recipes[name]
		if err := d.validateRecipe(name, recipe); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.Pins)) {
		if !identifier.MatchString(name) || !d.declares(d.Pins[name]) {
			return fmt.Errorf("pin %q needs a valid identifier and a declared entity", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.Views)) {
		view := d.Views[name]
		if !identifier.MatchString(name) || (view.Anchor != "" && !d.declares(view.Anchor)) {
			return fmt.Errorf("view %q needs a valid identifier and anchor", name)
		}
		if view.Target == "" {
			if view.LightPath != "" {
				return fmt.Errorf("view %q needs a target for its light path", name)
			}
		} else if view.Anchor == "" || view.Anchor == view.Target || !d.declares(view.Target) ||
			(view.LightPath != LightPathDirect && view.LightPath != LightPathWormhole) {
			return fmt.Errorf("view %q needs distinct declared observer and target entities and a valid light path", name)
		}
		if len(view.Dependencies) > maxRecords {
			return fmt.Errorf("view %q has more than %d dependencies", name, maxRecords)
		}
		seen := make(map[EntityPath]bool, len(view.Dependencies))
		for _, path := range view.Dependencies {
			if !d.declares(path) || seen[path] {
				return fmt.Errorf("view %q has an unknown or repeated dependency %q", name, path)
			}
			seen[path] = true
		}
	}
	return nil
}

// validateRelation checks endpoint identities and the kind-specific constraints of a relation.
func (d Construction) validateRelation(name string, relation Relation) error {
	if !identifier.MatchString(name) || !d.declares(relation.From) || !d.declares(relation.To) || relation.From == relation.To {
		return fmt.Errorf("relation %q needs a valid identifier and two distinct declared endpoints", name)
	}
	switch relation.Kind {
	case RelationWormhole:
	case RelationReferenceDistance:
		if relation.Distance == nil {
			return fmt.Errorf("relation %q requires a distance", name)
		}
	default:
		return fmt.Errorf("relation %q has unknown kind %q", name, relation.Kind)
	}
	if distance := relation.Distance; distance != nil {
		if math.IsNaN(distance.Value) || math.IsInf(distance.Value, 0) || distance.Value <= 0 || distance.Unit != DistanceLightYears {
			return fmt.Errorf("relation %q requires a finite positive distance in %s", name, DistanceLightYears)
		}
	}
	return nil
}

// validateRecipe checks a generator recipe’s identity, scope and declared inputs.
func (d Construction) validateRecipe(name string, recipe Recipe) error {
	if !identifier.MatchString(name) || !identifier.MatchString(recipe.Kind) || !versionIdentifier.MatchString(recipe.Version) {
		return fmt.Errorf("recipe %q needs valid key, kind and version identifiers", name)
	}
	if recipe.Parent != "" && !d.declares(recipe.Parent) {
		return fmt.Errorf("recipe %q refers to unknown parent %q", name, recipe.Parent)
	}
	if len(recipe.Parameters) > maxRecords {
		return fmt.Errorf("recipe %q has more than %d parameters", name, maxRecords)
	}
	for _, key := range slices.Sorted(maps.Keys(recipe.Parameters)) {
		if !identifier.MatchString(key) {
			return fmt.Errorf("recipe %q has invalid parameter identifier %q", name, key)
		}
	}
	return nil
}
