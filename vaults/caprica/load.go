package caprica

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/authoring"
)

// Load reads a bundled scene and profiles without filesystem fallback. In
// external mode it opens a regular scene asset of at most 16 MiB beneath the authoring
// document's directory, then uses Slayer's set reader. Use trusted set assets in a stable directory.
// A set's own references retain their existing resolution rules. Every
// view's when is checked first, as CheckShots checks it.
func Load(doc authoring.Document, directory string, store vaults.Store) (*Catalog, error) {
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	if err := CheckShots(doc); err != nil {
		return nil, err
	}
	if doc.Files != nil {
		scene, _, err := readBundledScene(doc, doc.Scene, false, nil)
		if err != nil {
			return nil, err
		}
		return New(doc, scene, store)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	local, err := filepath.Localize(string(doc.Scene))
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(local)
	if err != nil {
		return nil, err
	}
	const maxSetAssetBytes = 16 << 20
	if !info.Mode().IsRegular() || info.Size() > maxSetAssetBytes {
		return nil, fmt.Errorf("the Caprica scene asset %q must be a regular file no larger than %d bytes", doc.Scene, maxSetAssetBytes)
	}
	asset, err := doc.Scene.Open(root)
	if err != nil {
		return nil, err
	}
	defer asset.Close()
	info, err = asset.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("the Caprica scene asset %q must be a regular file", doc.Scene)
	}
	data, err := io.ReadAll(io.LimitReader(asset, maxSetAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSetAssetBytes {
		return nil, fmt.Errorf("the Caprica scene asset %q exceeds %d bytes", doc.Scene, maxSetAssetBytes)
	}
	scene, err := set.Read(filepath.Join(directory, local), data)
	if err != nil {
		return nil, err
	}
	return New(doc, scene, store)
}

// RenderSource reads the bundled Caprica world and resolves a named view
// to its set camera. The returned world is the complete native set, at
// the view's when if it gives one, and the bytes are its source as drawn.
// Every view's when is checked first, as CheckShots checks it.
func RenderSource(doc authoring.Document, view string) (set.Set, []byte, string, error) {
	if err := doc.Validate(); err != nil {
		return set.Set{}, nil, "", err
	}
	if doc.Files == nil {
		return set.Set{}, nil, "", fmt.Errorf("a Vaults draw requires a " +
			".yaz that carries its scene and profile files")
	}
	if err := CheckShots(doc); err != nil {
		return set.Set{}, nil, "", err
	}
	camera, exists := doc.Cameras[view]
	if !exists {
		return set.Set{}, nil, "", fmt.Errorf("a Vaults draw has no view %q", view)
	}
	source, native := doc.Scene, camera.Scene != ""
	if native {
		source = camera.Scene
	}
	scene, data, err := readBundledScene(doc, source, native, camera.When)
	if err != nil {
		return set.Set{}, nil, "", err
	}
	if err := checkRenderSource(scene, camera.Name, native); err != nil {
		return set.Set{}, nil, "", err
	}
	return scene, data, camera.Name, nil
}

// bundleReader reads a whole file from the document's archive.
func bundleReader(doc authoring.Document) func(authoring.AssetPath) ([]byte, error) {
	return func(path authoring.AssetPath) ([]byte, error) {
		file, err := doc.OpenAsset(path, nil)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return io.ReadAll(file)
	}
}

// readBundledScene reads a scene and the files it names from the
// document's archive. A shot's when is written over the scene first. A
// native scene reads meshes too, and its terrain pin from the bundle's
// sources.yaml.
func readBundledScene(doc authoring.Document, source authoring.AssetPath,
	native bool, when *authoring.When) (set.Set, []byte, error) {
	read := bundleReader(doc)
	data, err := read(source)
	if err != nil {
		return set.Set{}, nil, err
	}
	if when != nil {
		if data, err = shot(data, *when); err != nil {
			return set.Set{}, nil, fmt.Errorf("%s: %w", source, err)
		}
	}
	load := func(reference string) (string, []byte, error) {
		path, err := authoring.ResolveAsset(source, reference)
		if err != nil {
			return "", nil, err
		}
		content, err := read(path)
		return string(path), content, err
	}
	if !native {
		scene, err := set.ReadWithProfileAssets(string(source), data, load)
		return scene, data, err
	}
	scene, err := set.ReadWithBundleAssets(string(source), data, load)
	if err == nil {
		if _, grounded := scene.Ground(); grounded {
			_, pin, readErr := load("sources.yaml")
			if readErr != nil {
				return set.Set{}, nil, readErr
			}
			scene = scene.WithTerrainCatalogue(pin)
		}
	}
	return scene, data, err
}
