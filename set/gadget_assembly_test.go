package set

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	"gopkg.in/yaml.v3"
)

// coveringGadgets are the propulsion sets the tests read, one for each thing
// they check: two engines on the engine hardware library (l28e, whose drive
// the digest test changes, and vr38dett-nismo, whose library the freeze test
// changes), a turbine on the power unit library (j58), a radial engine on
// the radial library (shvetsov) and a ship's plant (mutsu). The other
// profiles are in manufacture/propulsion, where manufacture's tests read them.
var coveringGadgets = []string{"nissan-l28e", "nissan-vr38dett-nismo",
	"j58-power-unit", "shvetsov-ash-73tk-power-unit", "mutsu"}

// TestGadgetSetCopiesAreTheCoveringOnes checks that the folder holds the
// covering sets and no other, so that it does not grow a copy of every
// profile again.
func TestGadgetSetCopiesAreTheCoveringOnes(t *testing.T) {
	held, same := holdsOnlyTheCoveringSets(t, "testdata/propulsion")
	if !same {
		t.Fatalf("testdata/propulsion holds %v, want %v", held,
			slices.Sorted(slices.Values(coveringGadgets)))
	}
}

// holdsOnlyTheCoveringSets lists the sets a folder holds, by name and in
// order, and says whether they are the covering sets and no others.
func holdsOnlyTheCoveringSets(t *testing.T, directory string) ([]string, bool) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var held []string
	for _, entry := range entries {
		held = append(held, strings.TrimSuffix(entry.Name(), ".yaml"))
	}
	slices.Sort(held)
	return held, slices.Equal(held, slices.Sorted(slices.Values(coveringGadgets)))
}

// TestGadgetSetCopiesRefuseAnExtraOrAMissingSet is the anti-test of the
// check above: a folder with a copy more than the covering sets, or one
// fewer, is not the covering sets.
func TestGadgetSetCopiesRefuseAnExtraOrAMissingSet(t *testing.T) {
	folder := t.TempDir()
	for _, name := range coveringGadgets {
		if err := os.WriteFile(filepath.Join(folder, name+".yaml"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, same := holdsOnlyTheCoveringSets(t, folder); !same {
		t.Fatal("a folder of exactly the covering sets was refused")
	}
	extra := filepath.Join(folder, "toyota-2jz-ge.yaml")
	if err := os.WriteFile(extra, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, same := holdsOnlyTheCoveringSets(t, folder); same {
		t.Error("a folder with an extra set was let through")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(folder, "mutsu.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, same := holdsOnlyTheCoveringSets(t, folder); same {
		t.Error("a folder missing a covering set was let through")
	}
}

// TestGadgetMechanismProfilesAndSetsPassTheirSchemas reads each covering
// set and its profile: the profile passes the schema and the set resolves
// its three recipes.
func TestGadgetMechanismProfilesAndSetsPassTheirSchemas(t *testing.T) {
	const directory = "testdata/propulsion"
	schema := assemblySchema(t)
	for _, name := range coveringGadgets {
		study := filepath.Join(directory, name+".yaml")
		t.Run(filepath.Base(study), func(t *testing.T) {
			_, source := assemblyFolder(t, name)
			raw := source.Raw
			var candidate any
			if err := yaml.Unmarshal(raw, &candidate); err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(candidate); err != nil {
				t.Fatal(err)
			}
			scene, err := os.ReadFile(study)
			if err != nil {
				t.Fatal(err)
			}
			made, err := Read(study, scene)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"assembled", "cutaway", "exploded"} {
				row, ok := made.Recipe(name)
				if !ok || row.Kind() != manufacture.GadgetAssemblyKind || row.Digest() == "" {
					t.Fatal("unresolved recipe", name)
				}
			}
		})
	}
}

// assemblySchema is the schema every assembly profile passes, as the
// registry gives it.
func assemblySchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	const resource = "gadget-assembly.schema.json"
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(registry.AssemblySchema()))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(resource, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(resource)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

// assemblyFolder writes an assembly the registry builds as the files a
// scene of its own would name: its profile beside the libraries it reads,
// where it reads them. It gives the folder and what was written.
func assemblyFolder(t *testing.T, name string) (string, registry.Source) {
	t.Helper()
	found, err := registered()
	if err != nil {
		t.Fatal(err)
	}
	entry, err := found.FindAssembly(name)
	if err != nil {
		t.Fatal(err)
	}
	source, err := entry.Source(registry.Options{})
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	write := func(label string, raw []byte) {
		t.Helper()
		path := filepath.Join(folder, strings.TrimPrefix(label, "propulsion/"))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(source.Label, source.Raw)
	for _, library := range source.Libraries {
		write(library.Label, library.Raw)
	}
	return folder, source
}

// schemaLibraries are the libraries the library schema is checked
// against.
var schemaLibraries = []string{"engine-hardware.yaml",
	"opposed-diesel-hardware.yaml", "planetary.yaml",
	"power-unit-hardware.yaml", "radial-hardware.yaml"}

// assemblyLibraries are the libraries every assembly the registry holds
// reads, by label.
func assemblyLibraries(t *testing.T) map[string][]byte {
	t.Helper()
	found, err := registered()
	if err != nil {
		t.Fatal(err)
	}
	libraries := map[string][]byte{}
	for entry := range found.Under("machines") {
		assembly, err := found.FindAssembly(entry.Names().Short)
		if err != nil {
			continue
		}
		source, err := assembly.Source(registry.Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, library := range source.Libraries {
			libraries[library.Label] = library.Raw
		}
	}
	return libraries
}

// ownScene is the covering set of an assembly with its name changed to a
// file of its own, beside the profile written by assemblyFolder.
func ownScene(t *testing.T, folder, name string) (string, []byte) {
	t.Helper()
	scene, err := os.ReadFile(filepath.Join("testdata/propulsion", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(scene), "name: "+name, "file: "+name+".yaml")
	return filepath.Join(folder, "scene.yaml"), []byte(text)
}

func TestGadgetMechanismProfileChangesSetDigest(t *testing.T) {
	const name = "nissan-l28e"
	folder, source := assemblyFolder(t, name)
	path, scene := ownScene(t, folder, name)
	digest := func(data []byte) string {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, name+".yaml"), data, 0o600); err != nil {
			t.Fatal(err)
		}
		read, err := Read(path, scene)
		if err != nil {
			t.Fatal(err)
		}
		row, _ := read.Recipe("assembled")
		return row.Digest()
	}
	changed := []byte(strings.Replace(string(source.Raw), "crank: {hz: 1}", "crank: {hz: 2}", 1))
	if bytes.Equal(changed, source.Raw) {
		t.Fatal("the drive was not in the profile")
	}
	if digest(source.Raw) == digest(changed) {
		t.Fatal("changed drive did not invalidate the recipe")
	}
}

func TestGadgetMechanismLibrariesChangeDigestAndFreezeTheirBytes(t *testing.T) {
	const name = "nissan-vr38dett-nismo"
	folder, written := assemblyFolder(t, name)
	scene, source := ownScene(t, folder, name)
	library := filepath.Join(folder, "libraries", "engine-hardware.yaml")
	book, err := os.ReadFile(library)
	if err != nil {
		t.Fatal(err)
	}
	digest := func(contents []byte) string {
		t.Helper()
		if err := os.WriteFile(library, contents, 0o600); err != nil {
			t.Fatal(err)
		}
		read, err := Read(scene, source)
		if err != nil {
			t.Fatal(err)
		}
		resources, err := read.ProfileSources()
		if err != nil || len(resources) != 1+len(written.Libraries) || resources[library] != sha256.Sum256(contents) {
			t.Fatalf("library not frozen: %v %v", resources, err)
		}
		recipe, _ := read.Recipe("injector")
		return recipe.Digest()
	}
	updated := bytes.Replace(book, []byte("travel-m: 0.0011"), []byte("travel-m: 0.0012"), 1)
	if bytes.Equal(updated, book) {
		t.Fatal("the travel was not in the library")
	}
	if digest(book) == digest(updated) {
		t.Fatal("changed library did not invalidate the recipe")
	}
	if _, detected, err := ReadImported(scene, source); !detected || err != nil {
		t.Fatalf("assembly dependencies were not detected: %t %v", detected, err)
	}
}

func TestGadgetMechanismLibrariesAndPlanetaryExamplePassSchema(t *testing.T) {
	const resource = "gadget-assembly.schema.json"
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(registry.AssemblySchema()))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(resource, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(resource + "#/$defs/library")
	if err != nil {
		t.Fatal(err)
	}
	libraries := assemblyLibraries(t)
	checked := 0
	for label, raw := range libraries {
		if !slices.Contains(schemaLibraries, filepath.Base(label)) {
			continue
		}
		checked++
		var candidate any
		if err := yaml.Unmarshal(raw, &candidate); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(candidate); err != nil {
			t.Fatal(err)
		}
	}
	if checked != len(schemaLibraries) {
		t.Fatalf("checked %d libraries, want %d", checked, len(schemaLibraries))
	}
	const path = "testdata/planetary-gearbox.yaml"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path, raw); err != nil {
		t.Fatal(err)
	}
}
