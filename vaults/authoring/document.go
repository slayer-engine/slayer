// Package authoring reads and writes Vaults authoring documents.
package authoring

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/slayer-engine/slayer/vaults"
)

// Version identifies the authoring document shape, independently of any generator version.
const Version = 1

// Document is an authored world and its named views. Its records are data for
// an adapter, with no runtime world or renderer dependencies. Files lists
// the files a .yaz archive carries beside the document; a document read
// from one, or gathered from a folder, keeps where to open them from.
type Document struct {
	Version    int                       `yaml:"version"`
	World      string                    `yaml:"world"`
	Scene      AssetPath                 `yaml:"scene"`
	Cameras    map[string]Camera         `yaml:"cameras"`
	Entities   map[string]Entity         `yaml:"entities,omitempty"`
	Pins       map[string]Pin            `yaml:"pins,omitempty"`
	Generators map[string]Generator      `yaml:"generators,omitempty"`
	Files      map[AssetPath]BundledFile `yaml:"files,omitempty"`
	// source is the archive or folder the listed files are read from.
	source fileSource
}

// Camera names an existing camera within Scene. Anchor gives an ordered
// entity path from the world root. An empty path anchors at the root.
// Dependencies names additional authored entities needed by this view.
// When, if given, is the moment the view is drawn at.
type Camera struct {
	Name         string    `yaml:"name"`
	Scene        AssetPath `yaml:"scene,omitempty"`
	Anchor       []string  `yaml:"anchor,omitempty"`
	Dependencies []string  `yaml:"dependencies,omitempty"`
	When         *When     `yaml:"when,omitempty"`
}

// When is a shot's moment: the day, the time on the local clock as hhmm,
// and that clock's offset from UTC. Each means what the scene key of its
// name means. Drawing the view writes them over the scene it names, so
// one scene file serves many days.
type When struct {
	Date      string    `yaml:"date"`
	TimeOfDay *int      `yaml:"timeofday"`
	Offset    *Quantity `yaml:"utc-offset"`
}

// Quantity is a value and its unit, as a scene writes one.
type Quantity struct {
	Value *float64 `yaml:"value"`
	Unit  string   `yaml:"unit"`
}

// validate refuses a when that leaves out any of its keys. What the keys
// mean, and which values they refuse, is the set reader's to say when the
// view is drawn, so a shot is held to the scene keys' own rules.
func (when When) validate() error {
	if when.Date == "" || when.TimeOfDay == nil || when.Offset == nil ||
		when.Offset.Value == nil || when.Offset.Unit == "" {
		return fmt.Errorf("when needs a date, a timeofday and a " +
			"utc-offset with its value and unit")
	}
	return nil
}

// Entity declares an authored entity with optional scale, scene selector
// and source asset. An empty Parent means the world root.
type Entity struct {
	Kind     string       `yaml:"kind"`
	Scale    vaults.Scale `yaml:"scale,omitempty"`
	Parent   string       `yaml:"parent,omitempty"`
	Selector string       `yaml:"selector,omitempty"`
	Asset    AssetPath    `yaml:"asset,omitempty"`
}

// Pin gives a named hold on an authored entity.
type Pin struct {
	Entity string `yaml:"entity"`
}

// Generator records a generator kind, implementation version, optional
// explicit seed and count, and optional external configuration asset. An
// empty Parent means the world root.
type Generator struct {
	Kind    string    `yaml:"kind"`
	Version string    `yaml:"version"`
	Parent  string    `yaml:"parent,omitempty"`
	Seed    *uint64   `yaml:"seed,omitempty"`
	Count   *uint32   `yaml:"count,omitempty"`
	Spec    AssetPath `yaml:"spec,omitempty"`
}

// AssetPath is a slash-separated path relative to the authoring document.
type AssetPath string

var identifier = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
var versionIdentifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)
var pathPart = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// validate refuses a path that is not clean, relative and made of plain
// components, or that the platform cannot name.
func (p AssetPath) validate() error {
	value := string(p)
	if value == "." || !fs.ValidPath(value) {
		return fmt.Errorf("asset %q must be a clean relative path", p)
	}
	for _, part := range strings.Split(value, "/") {
		if !pathPart.MatchString(part) || strings.HasSuffix(part, ".") {
			return fmt.Errorf("asset %q has an unsupported path component", p)
		}
	}
	// Localize also rejects platform-specific device names on Windows.
	if _, err := filepath.Localize(value); err != nil {
		return fmt.Errorf("asset %q: %w", p, err)
	}
	return nil
}

// Open opens an asset under the supplied document directory. Root confines
// symlink resolution to that directory. The caller closes the returned file.
func (p AssetPath) Open(root *os.Root) (*os.File, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	if root == nil {
		return nil, fmt.Errorf("asset %q needs a document directory", p)
	}
	local, err := filepath.Localize(string(p))
	if err != nil {
		return nil, err
	}
	return root.Open(local)
}

// Validate checks authoring references and syntax. It does not open assets.
func (d Document) Validate() error {
	if d.Version != Version {
		return fmt.Errorf("version must be %d, got %d", Version, d.Version)
	}
	if !identifier.MatchString(d.World) {
		return fmt.Errorf("invalid world identifier %q", d.World)
	}
	if err := d.validateFiles(); err != nil {
		return err
	}
	if err := d.validateAssetReference(d.Scene); err != nil {
		return fmt.Errorf("scene: %w", err)
	}
	if len(d.Cameras) > maxRecords || len(d.Entities) > maxRecords ||
		len(d.Pins) > maxRecords || len(d.Generators) > maxRecords {
		return fmt.Errorf("a record group exceeds %d entries", maxRecords)
	}
	if len(d.Cameras) == 0 {
		return fmt.Errorf("at least one camera is required")
	}
	entityKeys := slices.Sorted(maps.Keys(d.Entities))
	for _, key := range entityKeys {
		entity := d.Entities[key]
		if !identifier.MatchString(key) || !identifier.MatchString(entity.Kind) {
			return fmt.Errorf("entity %q needs valid key and kind identifiers", key)
		}
		if entity.Scale != "" && !entity.Scale.Valid() {
			return fmt.Errorf("entity %q has unknown scale %q", key, entity.Scale)
		}
		if entity.Parent != "" {
			if _, ok := d.Entities[entity.Parent]; !ok {
				return fmt.Errorf("entity %q refers to unknown parent %q", key, entity.Parent)
			}
		}
		if entity.Selector != "" && !identifier.MatchString(entity.Selector) {
			return fmt.Errorf("entity %q has invalid selector %q", key, entity.Selector)
		}
		if entity.Asset != "" {
			if err := d.validateAssetReference(entity.Asset); err != nil {
				return fmt.Errorf("entity %q: %w", key, err)
			}
		}
	}
	if err := d.validateHierarchy(entityKeys); err != nil {
		return err
	}
	for _, key := range slices.Sorted(maps.Keys(d.Cameras)) {
		camera := d.Cameras[key]
		if !identifier.MatchString(key) || !identifier.MatchString(camera.Name) {
			return fmt.Errorf("camera %q needs valid key and selector identifiers", key)
		}
		if camera.Scene != "" {
			if err := d.validateAssetReference(camera.Scene); err != nil {
				return fmt.Errorf("camera %q scene: %w", key, err)
			}
		}
		if camera.When != nil && camera.Scene == "" {
			return fmt.Errorf("camera %q says a when and no scene: the "+
				"document's own scene is drawn as a space world, where "+
				"no sun is worked", key)
		}
		if camera.When != nil {
			if err := camera.When.validate(); err != nil {
				return fmt.Errorf("camera %q: %w", key, err)
			}
		}
		parent := ""
		for _, entity := range camera.Anchor {
			record, ok := d.Entities[entity]
			if !ok || record.Parent != parent {
				return fmt.Errorf("camera %q has an invalid anchor path %q", key, camera.Anchor)
			}
			parent = entity
		}
		seen := make(map[string]bool, len(camera.Dependencies))
		for _, entity := range camera.Dependencies {
			if _, ok := d.Entities[entity]; !ok {
				return fmt.Errorf("camera %q refers to unknown dependency %q", key, entity)
			}
			if seen[entity] {
				return fmt.Errorf("camera %q repeats dependency %q", key, entity)
			}
			seen[entity] = true
		}
	}
	for _, key := range slices.Sorted(maps.Keys(d.Pins)) {
		if !identifier.MatchString(key) {
			return fmt.Errorf("invalid pin identifier %q", key)
		}
		target := d.Pins[key].Entity
		if _, ok := d.Entities[target]; !ok {
			return fmt.Errorf("pin %q refers to unknown entity %q", key, target)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(d.Generators)) {
		generator := d.Generators[key]
		if !identifier.MatchString(key) || !identifier.MatchString(generator.Kind) ||
			!versionIdentifier.MatchString(generator.Version) {
			return fmt.Errorf("generator %q needs valid key, kind and version identifiers", key)
		}
		if generator.Parent != "" {
			if _, ok := d.Entities[generator.Parent]; !ok {
				return fmt.Errorf("generator %q refers to unknown parent %q", key, generator.Parent)
			}
		}
		if generator.Spec != "" {
			if err := d.validateAssetReference(generator.Spec); err != nil {
				return fmt.Errorf("generator %q: %w", key, err)
			}
		}
	}
	return nil
}

// validateHierarchy refuses a parent cycle among the entities.
func (d Document) validateHierarchy(keys []string) error {
	// Record the traversal that first visited each parent chain. Encountering
	// that traversal again proves a cycle. Earlier walks already reached root.
	visited := make(map[string]string, len(keys))
	for _, key := range keys {
		for ancestor := key; ancestor != ""; ancestor = d.Entities[ancestor].Parent {
			if first, ok := visited[ancestor]; ok {
				if first == key {
					return fmt.Errorf("entity %q is in a parent cycle at %q", key, ancestor)
				}
				break
			}
			visited[ancestor] = key
		}
	}
	return nil
}
