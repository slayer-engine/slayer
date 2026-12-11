package session

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/trace/hand"
)

const (
	// jobSchemaPath is the job schema, as the tests see it.
	jobSchemaPath = "../job/job.schema.json"
	// handSourcePath is the folder of the hands, whose sources name the
	// profile keys each kind keeps.
	handSourcePath = "../trace/hand"
	// jobSchemaName is what a job's $schema says.
	jobSchemaName = "https://github.com/janearc/slayer/schemas/job-v1.json"
	// notBuilt is what hand.New says of a kind that is named only.
	notBuilt = "not built yet"
	// unknownKey is what hand.New says of a profile key a kind refuses.
	unknownKey = "unknown profile key"
	// stranger is a key no block takes, to make a reader list its keys.
	stranger = "zzz-not-a-key"
	// fileMode is the mode of the files the tests write.
	fileMode = 0o600
	// legacyLamp is a set with no $schema holding one carrying lamp,
	// which the reader checks key by key without the schema.
	legacyLamp = "scene:\n  lamps: [{name: lantern, carries: {%s: 1}}]\n"
	// middle is the share of a range that a probe value sits at.
	middle = 0.5
	// defaultHigh is the top of a range a schema leaves open.
	defaultHigh = 1.0
)

// schemaSets are the two schema files of a set, with the $schema each
// says in a scene.
var schemaSets = map[string]string{
	"../set/ecosystem.schema.json":    set.EcosystemSchema,
	"../set/ecosystem-v2.schema.json": strings.Replace(set.EcosystemSchema, "v1", "v2", 1),
}

// schemaNode is the part of a schema file at a path of keys.
func schemaNode(t *testing.T, path string, keys ...string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var node map[string]any
	if err := json.Unmarshal(raw, &node); err != nil {
		t.Fatal(path, err)
	}
	for _, key := range keys {
		next, ok := node[key].(map[string]any)
		if !ok {
			t.Fatalf("%s has nothing at %s", path, strings.Join(keys, "."))
		}
		node = next
	}
	return node
}

// propertyNames are the properties a schema node declares, sorted.
func propertyNames(t *testing.T, node map[string]any) []string {
	t.Helper()
	properties, ok := node["properties"].(map[string]any)
	if !ok {
		t.Fatal("a schema node with no properties")
	}
	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// bound is a schema's bound under the first of its spellings that it
// uses, or the fallback when it uses none.
func bound(node map[string]any, fallback float64, spellings ...string) float64 {
	for _, spelling := range spellings {
		if value, ok := node[spelling].(float64); ok {
			return value
		}
	}
	return fallback
}

// validValue is a value the schema takes, written as YAML: the first of
// an enum, true for a flag, the middle of a number's range, else a word.
func validValue(node map[string]any) string {
	if values, ok := node["enum"].([]any); ok && len(values) > 0 {
		return fmt.Sprint(values[0])
	}
	switch node["type"] {
	case "boolean":
		return "true"
	case "number":
		low := bound(node, 0, "minimum", "exclusiveMinimum")
		high := bound(node, defaultHigh, "maximum", "exclusiveMaximum")
		return strconv.FormatFloat(low+(high-low)*middle, 'g', -1, 64)
	case "integer":
		low := bound(node, 0, "minimum", "exclusiveMinimum")
		high := bound(node, defaultHigh, "maximum", "exclusiveMaximum")
		return strconv.FormatFloat(math.Round(low+(high-low)*middle), 'g', -1, 64)
	}
	return "oil"
}

// profileProperties are the profile keys the job schema takes of a hand,
// each with its schema.
func profileProperties(t *testing.T) map[string]map[string]any {
	t.Helper()
	profile := schemaNode(t, jobSchemaPath, "$defs", "hand", "properties", "profile")
	found := map[string]map[string]any{}
	for _, name := range propertyNames(t, profile) {
		found[name] = profile["properties"].(map[string]any)[name].(map[string]any)
	}
	return found
}

// handKinds are the kinds the job schema names for a hand.
func handKinds(t *testing.T) []string {
	t.Helper()
	kind := schemaNode(t, jobSchemaPath, "$defs", "hand", "properties", "kind")
	var kinds []string
	for _, each := range kind["enum"].([]any) {
		kinds = append(kinds, each.(string))
	}
	return kinds
}

// handSourceKeys are the keys of each map[string]float64 written out in
// the hands' sources: the tables a kind keeps its profile defaults in.
func handSourceKeys(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(handSourcePath, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(node ast.Node) bool {
			keys = append(keys, floatMapKeys(node)...)
			return true
		})
	}
	return keys
}

// floatMapKeys are the string keys of a map[string]float64 literal, or
// none when the node is anything else.
func floatMapKeys(node ast.Node) []string {
	literal, ok := node.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	table, ok := literal.Type.(*ast.MapType)
	if !ok || fmt.Sprint(table.Key) != "string" || fmt.Sprint(table.Value) != "float64" {
		return nil
	}
	var keys []string
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if name, ok := pair.Key.(*ast.BasicLit); ok && name.Kind == token.STRING {
			unquoted, _ := strconv.Unquote(name.Value)
			keys = append(keys, unquoted)
		}
	}
	return keys
}

// tried is what hand.New made of one profile key with one value.
type tried struct {
	built, accepted bool
	err             error
}

// tryKey feeds a kind one profile key. A kind not built yet refuses
// everything and says so; a kind that is built either takes the key, or
// says it is unknown, or says something else about its value.
func tryKey(kind, key string, value float64) tried {
	_, err := hand.New(kind, "", map[string]float64{key: value})
	switch {
	case err == nil:
		return tried{built: true, accepted: true}
	case strings.Contains(err.Error(), notBuilt):
		return tried{}
	case strings.Contains(err.Error(), unknownKey):
		return tried{built: true}
	}
	return tried{built: true, err: err}
}

// accepted is every profile key each built kind takes, found by feeding
// it each key of the job schema, each at a value the schema allows. A
// kind that is not built is left out, and is picked up when it is built.
// A key a built kind takes but not at a value the schema allows fails.
func accepted(t *testing.T) map[string][]string {
	t.Helper()
	taken := map[string][]string{}
	properties := profileProperties(t)
	for _, kind := range handKinds(t) {
		for key, node := range properties {
			value, _ := strconv.ParseFloat(validValue(node), 64)
			switch got := tryKey(kind, key, value); {
			case got.err != nil:
				t.Errorf("hand %s takes profile key %q but refuses %v, "+
					"which the job schema allows: %v", kind, key, value, got.err)
			case got.accepted:
				taken[kind] = append(taken[kind], key)
			}
		}
		slices.Sort(taken[kind])
	}
	return taken
}

// builtKinds are the kinds of hand that are built, by asking each for
// an empty profile.
func builtKinds(t *testing.T) (built, waiting []string) {
	t.Helper()
	for _, kind := range handKinds(t) {
		if _, err := hand.New(kind, "", nil); err != nil &&
			strings.Contains(err.Error(), notBuilt) {
			waiting = append(waiting, kind)
			continue
		}
		built = append(built, kind)
	}
	return built, waiting
}

// Every profile key a built hand takes is a property of a hand's profile
// in the job schema, and every property there is taken by some hand. A
// property no built hand takes waits, with a note, while a kind is not
// built; once every kind is built, it fails.
func TestHandProfileKeysMatchTheJobSchema(t *testing.T) {
	properties := profileProperties(t)
	built, waiting := builtKinds(t)
	if len(built) == 0 {
		t.Fatal("no kind of hand is built; the contract has nothing to hold")
	}
	taken := accepted(t)
	sourceKeys := handSourceKeys(t)
	for kind, keys := range taken {
		for _, key := range keys {
			if !slices.Contains(sourceKeys, key) {
				t.Errorf("hand %s takes profile key %q, but no defaults "+
					"table in the hands' sources lists it, so the search "+
					"for keys the schema lacks cannot see this kind", kind, key)
			}
		}
	}
	for _, key := range sourceKeys {
		if _, listed := properties[key]; listed {
			continue
		}
		for _, kind := range built {
			if got := tryKey(kind, key, middle); got.accepted || got.err != nil {
				t.Errorf("hand %s takes profile key %q, which the job "+
					"schema does not list for a hand's profile", kind, key)
			}
		}
	}
	for key := range properties {
		if anyTakes(taken, key) {
			continue
		}
		if len(waiting) == 0 {
			t.Errorf("the job schema lists profile key %q, which no "+
				"kind of hand takes", key)
			continue
		}
		t.Logf("profile key %q waits for a kind not built: %v", key, waiting)
	}
}

// anyTakes is whether any kind's keys hold the key.
func anyTakes(taken map[string][]string, key string) bool {
	for _, keys := range taken {
		if slices.Contains(keys, key) {
			return true
		}
	}
	return false
}

// Each profile key a hand takes, set to a value the schema allows in a
// job of a real $schema, passes the job reader's schema check, the same
// one slayer draw reads a job through.
func TestEveryTakenHandKeyPassesTheJobReader(t *testing.T) {
	properties := profileProperties(t)
	for kind, keys := range accepted(t) {
		for _, key := range keys {
			text := fmt.Sprintf("$schema: %s\nscene: {set: moonlake.yaml}\n"+
				"film: {hands: [{name: h, kind: %s, profile: {%s: %s}}]}\n",
				jobSchemaName, kind, key, validValue(properties[key]))
			path := filepath.Join(t.TempDir(), "job.yaml")
			if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
				t.Fatal(err)
			}
			if _, err := job.Read(path); err != nil {
				t.Errorf("hand %s takes profile key %q, but the job "+
					"reader refuses it:\n%s\n%v", kind, key, text, err)
			}
		}
	}
}

// carriesKeys are the keys the set reader takes of a lamp's carries,
// listed by its own refusal of a key it does not take.
func carriesKeys(t *testing.T) []string {
	t.Helper()
	_, err := set.Read("lamp", []byte(fmt.Sprintf(legacyLamp, stranger)))
	if err == nil {
		t.Fatal("the set reader took a key no block takes")
	}
	said := err.Error()
	start := strings.Index(said, "takes [")
	end := strings.LastIndex(said, "]")
	if start < 0 || end < start {
		t.Fatalf("the set reader's refusal lists no keys: %v", err)
	}
	return strings.Fields(said[start+len("takes [") : end])
}

// A lamp's carries takes the same keys in the reader as in both set
// schemas, and each key, at a value its schema allows beside a hand,
// passes the reader with that schema named.
func TestLampCarriesKeysMatchTheSetSchemas(t *testing.T) {
	read := carriesKeys(t)
	slices.Sort(read)
	for path, name := range schemaSets {
		carries := schemaNode(t, path, "$defs", "paintLamps", "items",
			"properties", "carries")
		listed := propertyNames(t, carries)
		if !slices.Equal(read, listed) {
			t.Errorf("%s lists carries keys %v, but the reader takes %v",
				path, listed, read)
		}
		for _, key := range listed {
			value := validValue(carries["properties"].(map[string]any)[key].(map[string]any))
			body := fmt.Sprintf("hand: oil, %s: %s", key, value)
			text := fmt.Sprintf("$schema: %s\nscene:\n  name: pane\n  cameras: {}\n"+
				"  film: {width: 10, height: 10, rays: 1, filter: grid, "+
				"exposure: 1, wide: 60}\n  lamps:\n    - name: lantern\n"+
				"      carries: {%s}\n", name, body)
			if key == "hand" {
				text = strings.Replace(text, "hand: oil, hand: oil", "hand: oil", 1)
			}
			if _, err := set.Read("pane", []byte(text)); err != nil {
				t.Errorf("%s: carries key %q is refused by the reader: %v",
					path, key, err)
			}
		}
	}
}
