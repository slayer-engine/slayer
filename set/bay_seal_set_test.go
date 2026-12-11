package set_test

import (
	"github.com/slayer-engine/slayer/set"
	"os"
	"strings"
	"testing"
)

func TestBaySealSetPassesBothSchemas(t *testing.T) {
	raw, err := os.ReadFile("testdata/bay-seal.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"v1", "v2"} {
		source := strings.ReplaceAll(string(raw), "ecosystem-v2.json", "ecosystem-"+version+".json")
		if version == "v1" {
			source = strings.ReplaceAll(source, "  setting: space\n", "")
		}
		read, err := set.Read("testdata/bay-seal.yaml", []byte(source))
		if err != nil {
			t.Fatalf("%s: %v", version, err)
		}
		if len(read.Things()) != 1 || read.Things()[0].Kind() != "animal-profile" {
			t.Fatalf("%s parsed wrong specimen", version)
		}
		unknown := strings.ReplaceAll(source, "species: harbor-seal", "species: unknown-seal")
		if _, err := set.Read("testdata/bay-seal.yaml", []byte(unknown)); err == nil {
			t.Fatalf("%s accepted unknown species", version)
		}
	}
}
