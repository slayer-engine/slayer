package catalogue

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
)

func TestInventoryVehiclePowerUnitsAndCatalogueLinks(t *testing.T) {
	expected := map[string]manufacture.VehiclePowerUnit{
		"747-8":  {Kind: "ge-genx-2b-display", Count: 4},
		"f-14":   {Kind: "pwa-tf30-tomcat-display", Count: 2},
		"mig-25": {Kind: "tumansky-r15b-300-display", Count: 2},
		"mig-31": {Kind: "soloviev-d30f6-display", Count: 2},
	}
	var out, failed bytes.Buffer
	if status := tool(context.Background()).Run(
		[]string{"inventory", "747-8", "f-14", "mig-25", "mig-31"}, &out, &failed,
	); status != 0 {
		t.Fatal(failed.String())
	}
	var rows []inventoryRow
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil || len(rows) != len(expected) {
		t.Fatalf("unexpected inventory: %s, %v", out.String(), err)
	}
	for _, row := range rows {
		if len(row.PowerUnits) != 1 || row.PowerUnits[0] != expected[row.Kind] {
			t.Errorf("invalid power-unit association for %s: %+v", row.Kind, row.PowerUnits)
		}
	}
	offered, err := readMenu()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := offered.selectEntries([]string{"mig-25", expected["mig-25"].Kind})
	if err != nil {
		t.Fatal(err)
	}
	volume := book{}
	for _, entry := range entries {
		volume.Cards = append(volume.Cards, card{Entry: entry, Detail: "quick"})
	}
	path := t.TempDir()
	if err := volume.write(path); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(path, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	anchor := expected["mig-25"].Kind + "-quick"
	if !bytes.Contains(page, []byte(`href="#`+anchor+`"`)) || !bytes.Contains(page, []byte(`id="`+anchor+`"`)) {
		t.Fatal("missing link from airframe to standalone gadget")
	}
}
