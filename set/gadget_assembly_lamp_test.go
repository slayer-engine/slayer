package set

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	"gopkg.in/yaml.v3"
)

// TestAssemblyLampStudyPassesTheSchema reads the lamp study's profile
// against the assembly schema and its dusk set as a set, which resolves
// the profile as a gadget assembly; and finds the schema refusing a lamp
// with no solid and a lamp too hot.
func TestAssemblyLampStudyPassesTheSchema(t *testing.T) {
	const schemaFile = "gadget-assembly.schema.json"
	const profile = "../testdata/assembly-lamps/lamp-beam.yaml"
	const study = "../testdata/assembly-lamps/lamp-dusk.yaml"
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(registry.AssemblySchema()))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaFile, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	passes := func(text string) error {
		var candidate any
		if err := yaml.Unmarshal([]byte(text), &candidate); err != nil {
			t.Fatal(err)
		}
		return schema.Validate(candidate)
	}
	if err := passes(string(written)); err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []struct{ old, new string }{
		{"  - id: drop\n", "  - id: drop\n    lamp: {kelvin: 2200, watts: 40}\n"},
		{"kelvin: 2200", "kelvin: 12000"},
	} {
		changed := strings.Replace(string(written), wrong.old, wrong.new, 1)
		if changed == string(written) {
			t.Fatal("invalid test case", wrong.old)
		}
		if passes(changed) == nil {
			t.Errorf("the schema took %q", wrong.new)
		}
	}
	scene, err := os.ReadFile(study)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Read(study, scene)
	if err != nil {
		t.Fatal(err)
	}
	row, ok := made.Recipe("lamps")
	if !ok || row.Kind() != manufacture.GadgetAssemblyKind {
		t.Fatal("the study's lamps are no gadget assembly")
	}
}

// TestTheLampStudyIsAtDusk works the lamp study's sun from its place, day
// and time, as a set does, and finds it 2 to 4 degrees under the horizon,
// as the study's header says: dusk, with the sky not yet dark.
func TestTheLampStudyIsAtDusk(t *testing.T) {
	const study = "../testdata/assembly-lamps/lamp-dusk.yaml"
	const highest, lowest = -2, -4
	scene, err := os.ReadFile(study)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Read(study, scene)
	if err != nil {
		t.Fatal(err)
	}
	sun, ok := made.Sunlit()
	_, altitude := sun.Where()
	if !ok || !(altitude <= highest && altitude >= lowest) {
		t.Fatalf("the study's sun stands at %.2f degrees, sunlit %v",
			altitude, ok)
	}
	t.Logf("the study's sun stands at %.2f degrees", altitude)
}
