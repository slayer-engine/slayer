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

// TestStillsPassTheSchema reads the distillery's two stills against the
// assembly schema, and their study as a set, which resolves each as a
// gadget assembly; and finds the schema refusing a turned solid of two
// points and a tube with no radius.
func TestStillsPassTheSchema(t *testing.T) {
	const wash = "../testdata/distillery/wash-still.yaml"
	const spirit = "../testdata/distillery/spirit-still.yaml"
	const study = "../testdata/distillery/studies/stills.yaml"
	passes := stillsSchema(t)
	written := stillsFile(t, wash)
	for _, file := range []string{wash, spirit} {
		if err := passes(stillsFile(t, file)); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	for _, wrong := range []struct{ old, new string }{
		{"[[0, 0], [1.35, 0], [1.35, 1.05], [0, 1.05]]", "[[0, 0], [1.35, 0]]"},
		{"radius: 0.18\n", "\n"},
	} {
		changed := strings.Replace(written, wrong.old, wrong.new, 1)
		if changed == written {
			t.Fatal("invalid test case", wrong.old)
		}
		if passes(changed) == nil {
			t.Errorf("the schema took %q for %q", wrong.new, wrong.old)
		}
	}
	made, err := Read(study, []byte(stillsFile(t, study)))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"wash still", "spirit still"} {
		row, ok := made.Recipe(name)
		if !ok || row.Kind() != manufacture.GadgetAssemblyKind {
			t.Errorf("the study's %s is no gadget assembly", name)
		}
	}
}

// stillsSchema is a check of text against the assembly schema in a file.
func stillsSchema(t *testing.T) func(string) error {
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
	return func(text string) error {
		var candidate any
		if err := yaml.Unmarshal([]byte(text), &candidate); err != nil {
			t.Fatal(err)
		}
		return schema.Validate(candidate)
	}
}

// stillsFile is a file's text.
func stillsFile(t *testing.T, file string) string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
