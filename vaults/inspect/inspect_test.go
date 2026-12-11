package inspect

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// scene is a Caprica Vaults document in the tree.
const scene = "../../testdata/caprica-binary/vaults-authoring.yaz"

// Run writes the camera's result as JSON, and makes the database.
func TestRunWritesTheCamerasResult(t *testing.T) {
	document, err := filepath.Abs(scene)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = Run(Request{Document: document, Camera: "transfer",
		Store: filepath.Join(t.TempDir(), "vault.db")}, &out)
	if err != nil {
		t.Fatal(err)
	}
	var result struct{ Camera string }
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Camera != "transfer" {
		t.Fatalf("answered for camera %q", result.Camera)
	}
}

// the anti-test: a document that is not there, and a camera the
// document does not have, are refused and write nothing.
// anti-test of TestRunWritesTheCamerasResult
func TestRunRefusesAMissingDocumentAndAnUnknownCamera(t *testing.T) {
	document, err := filepath.Abs(scene)
	if err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(t.TempDir(), "vault.db")
	for name, request := range map[string]Request{
		"missing document": {Document: filepath.Join(t.TempDir(),
			"none.yaz"), Camera: "transfer", Store: store},
		"unknown camera": {Document: document, Camera: "no such camera",
			Store: store},
	} {
		var out bytes.Buffer
		if err := Run(request, &out); err == nil || out.Len() != 0 {
			t.Errorf("%s gave %v and wrote %q", name, err, out.String())
		}
	}
}
