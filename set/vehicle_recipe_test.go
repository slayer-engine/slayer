package set

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/slayer-engine/manufactory/manufacture"
	"gopkg.in/yaml.v3"
)

func TestVehicleProfileSetUsesExternalYAML(t *testing.T) {
	file := movedSet(t, "vehicles/showcase.yaml")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	row, ok := scene.Recipe("tern-utility-twin")
	if !ok || row.Kind() != manufacture.VehicleProfileKind || row.Digest() == "" {
		t.Fatal("external vehicle recipe was not compiled")
	}
	units, err := manufacture.VehiclePowerUnits(*row.profileKind)
	if err != nil || len(units) != 1 || units[0].Kind != "pwc-pt6a-68" || units[0].Count != 2 {
		t.Fatalf("external vehicle power units: %+v, %v", units, err)
	}
	sources, err := scene.ProfileSources()
	if err != nil || len(sources) != 1 {
		t.Fatalf("vehicle profile sources: %v, %v", sources, err)
	}
}

func TestVehicleProfileDocumentsMeetTheirSchema(t *testing.T) {
	const file = "../../manufactory/manufacture/vehicles/vehicle.schema.json"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(file, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(file)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob("../../manufactory/manufacture/vehicles/*.yaml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("stock vehicle paths: %v, %v", paths, err)
	}
	validate := func(t *testing.T, path string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var document any
		if err := yaml.Unmarshal(raw, &document); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(document); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			validate(t, path)
		})
	}
	t.Run("tern-utility-twin.yaml", func(t *testing.T) {
		validate(t, movedSet(t, "vehicles/tern-utility-twin.yaml"))
	})
}

// The power gallery in slayer-sets names this repository's manufacture
// profiles by a path up from its own folder, so it is not read here.
func TestVehicleProfileStudySetsRead(t *testing.T) {
	for _, path := range []string{movedSet(t, "vehicles/intake-study.yaml")} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Read(path, raw); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}
