//go:build draw

package door

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDrawOceanSchoolFromJob(t *testing.T) {
	directory := t.TempDir()
	env := envIn(t, context.Background(), directory)
	example := filepath.Join("..", "doc", "examples", "jobs", "ocean-school.yaml")
	authored, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	job := written(t, directory, "school.yaml", strings.ReplaceAll(string(authored), "../../../out/", ""))
	drew(t, env, job)
	output := filepath.Join(directory, "ocean-school.png")
	if _, err := os.Stat(filepath.Join(directory, "ocean-school.pfm")); err != nil {
		t.Fatal(err)
	}
	picture := pictureOf(t, output)
	if picture.Bounds().Dx() != 65 || picture.Bounds().Dy() != 33 {
		t.Fatalf("ocean school picture dimensions %v", picture.Bounds())
	}
	center := picture.RGBAAt(32, 16)
	if center.R == 0 || center.G == 0 || center.B != 0 {
		t.Fatalf("ocean school center pixel has unexpected light: %v", center)
	}
}
