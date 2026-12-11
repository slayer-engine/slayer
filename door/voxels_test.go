package door

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel/vox"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
)

// cubeSpec is the spec of eight cubes the example carves.
const cubeSpec = "testdata/voxels/cube.yaml"

func Example_voxels() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now, Directory: here})
	got := running(Tool(env), "voxels", "carve", cubeSpec, "--out",
		"cube.vox", "--dry-run")
	fmt.Println(got.code, strings.TrimSpace(got.said))
	// Output: 0 would write cube.vox: 2 by 2 by 2 cubes, 8 filled, 1128 bytes
}

// slayer voxels --help shows the verb's line and its flag.
func TestVoxelsHelpIsShown(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "voxels", "--help")
	for _, want := range []string{"carve .vox assets from a spec", "--out",
		"--dry-run"} {
		if got.code != nothing || !strings.Contains(got.said, want) {
			t.Fatalf("no %q: exit %d, said %s, wrong %s", want, got.code,
				got.said, got.wrongSaid)
		}
	}
}

// carve writes the model, the same bytes twice over, which read back as
// a .vox file; a second carve to the same place replaces the first.
func TestVoxelsCarveWritesTheSameBytesEveryTime(t *testing.T) {
	env, _ := cacheEnv(t)
	spec, err := filepath.Abs(cubeSpec)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	var carved [][]byte
	for _, name := range []string{"one.vox", "two.vox", "two.vox"} {
		out := filepath.Join(folder, name)
		got := running(Tool(env), "voxels", "carve", spec, "--out", out)
		if got.code != nothing || !strings.HasPrefix(got.said, "wrote ") {
			t.Fatalf("carve: exit %d, said %q, wrong %q", got.code, got.said,
				got.wrongSaid)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		carved = append(carved, data)
	}
	if !bytes.Equal(carved[0], carved[1]) || !bytes.Equal(carved[1],
		carved[2]) {
		t.Error("one spec carved two files")
	}
	g, err := vox.Read(carved[0], 0, 1)
	if err != nil || g.Dims() != maths.V(2, 2, 2) || g.At(1, 1, 1) != 1 {
		t.Errorf("the carve reads back as %v, %v", g, err)
	}
}

// a dry run carves and says what it would write, and writes nothing.
func TestVoxelsDryRunWritesNothing(t *testing.T) {
	env, _ := cacheEnv(t)
	spec, err := filepath.Abs(cubeSpec)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "cube.vox")
	got := running(Tool(env), "voxels", "carve", spec, "--out", out,
		"--dry-run")
	if got.code != nothing || !strings.HasPrefix(got.said, "would write ") {
		t.Fatalf("dry run: exit %d, said %q, wrong %q", got.code, got.said,
			got.wrongSaid)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("a dry run wrote the file: %v", err)
	}
}

// the anti-test: no word, a word voxels does not take, no --out, two
// specs, a spec that is not there and one that cannot be carved are each
// refused by name, say nothing and write nothing.
// anti-test of TestVoxelsCarveWritesTheSameBytesEveryTime
func TestVoxelsRefusesWhatItCannotCarve(t *testing.T) {
	env, _ := cacheEnv(t)
	folder := t.TempDir()
	spec, err := filepath.Abs(cubeSpec)
	if err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(folder, "bad.yaml")
	if err := os.WriteFile(bad, []byte("dims: [2, 2]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(folder, "out.vox")
	for _, args := range [][]string{
		{"voxels"},
		{"voxels", "whittle", spec, "--out", out},
		{"voxels", "carve", spec},
		{"voxels", "carve", spec, spec, "--out", out},
		{"voxels", "carve", filepath.Join(folder, "gone.yaml"), "--out", out},
		{"voxels", "carve", bad, "--out", out},
	} {
		got := running(Tool(env), args...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, "voxels") {
			t.Errorf("%q: exit %d, said %q, wrong %q", args, got.code,
				got.said, got.wrongSaid)
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("a refusal wrote the file: %v", err)
	}
}

// specCopy is a copy of the cube spec in a folder of its own, and the
// folder.
func specCopy(t *testing.T) (string, string) {
	t.Helper()
	source, err := os.ReadFile(cubeSpec)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	spec := filepath.Join(folder, "cube.yaml")
	if err := os.WriteFile(spec, source, 0o600); err != nil {
		t.Fatal(err)
	}
	return spec, folder
}

// names is what a folder holds, by name.
func names(t *testing.T, folder string) []string {
	t.Helper()
	held, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, each := range held {
		out = append(out, each.Name())
	}
	return out
}

// --out that is the spec, however it is spelled, is refused, and the spec
// is as it was.
// anti-test of TestVoxelsCarveWritesTheSameBytesEveryTime
func TestVoxelsRefusesToWriteOverItsSpec(t *testing.T) {
	env, _ := cacheEnv(t)
	spec, folder := specCopy(t)
	before, err := os.ReadFile(spec)
	if err != nil {
		t.Fatal(err)
	}
	spelled := filepath.Join(folder, "sub", "..", ".", "cube.yaml")
	got := running(Tool(env), "voxels", "carve", spec, "--out", spelled)
	if got.code == nothing || !strings.Contains(got.wrongSaid, "the spec") {
		t.Errorf("exit %d, wrong %q", got.code, got.wrongSaid)
	}
	after, err := os.ReadFile(spec)
	if err != nil || !bytes.Equal(before, after) {
		t.Errorf("the spec changed: %v", err)
	}
}

// A carve leaves its folder holding the spec and the model and nothing
// else; one whose rename fails, onto a folder, or whose folder is not
// there, leaves no part of a file behind.
func TestVoxelsWritesWholeOrNotAtAll(t *testing.T) {
	env, _ := cacheEnv(t)
	spec, folder := specCopy(t)
	out := filepath.Join(folder, "cube.vox")
	if got := running(Tool(env), "voxels", "carve", spec, "--out",
		out); got.code != nothing {
		t.Fatalf("carve: %s", got.wrongSaid)
	}
	if held := names(t, folder); len(held) != 2 {
		t.Errorf("the folder holds %v", held)
	}
	taken := filepath.Join(folder, "taken")
	if err := os.Mkdir(taken, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{taken,
		filepath.Join(folder, "gone", "cube.vox")} {
		if got := running(Tool(env), "voxels", "carve", spec, "--out",
			target); got.code == nothing {
			t.Errorf("a carve onto %s was written", target)
		}
	}
	if held := names(t, folder); len(held) != 3 {
		t.Errorf("a failed carve left %v", held)
	}
}

// workedVoxelYAML reads the YAML blocks in the worked spec section.
func workedVoxelYAML(t *testing.T, page string) []string {
	t.Helper()
	raw, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(raw), "\n## A worked spec\n")
	if !found {
		t.Fatal("the page has no worked spec section")
	}
	var blocks []string
	rest, _, _ := strings.Cut(section, "\n## ")
	for {
		_, after, found := strings.Cut(rest, "```yaml\n")
		if !found {
			return blocks
		}
		block, tail, _ := strings.Cut(after, "```")
		blocks, rest = append(blocks, block), tail
	}
}

// The worked spec on the verb's page carves, and the set on the page reads
// the boulder it carves and stages it: the page says what is true.
func TestTheWorkedSpecOnThePageCarvesAndItsSetStages(t *testing.T) {
	blocks := workedVoxelYAML(t, "voxels-carve.md")
	if len(blocks) != 2 {
		t.Fatalf("the worked example has %d yaml blocks, wanted the spec and the set",
			len(blocks))
	}
	folder := t.TempDir()
	spec := filepath.Join(folder, "boulder-spec.yaml")
	if err := os.WriteFile(spec, []byte(blocks[0]), 0o600); err != nil {
		t.Fatal(err)
	}
	env, _ := cacheEnv(t)
	got := running(Tool(env), "voxels", "carve", spec, "--out",
		filepath.Join(folder, "boulder.vox"))
	if got.code != nothing {
		t.Fatalf("the worked spec: %s", got.wrongSaid)
	}
	read, err := set.Read(filepath.Join(folder, "boulder.yaml"),
		[]byte(blocks[1]))
	if err != nil {
		t.Fatal(err)
	}
	said, _ := read.World()
	if grids := said.Voxels(); len(grids) != 1 ||
		grids[0].Grid().Dims() != maths.V(48, 28, 40) ||
		grids[0].Grid().Size() != 0.1 {
		t.Fatalf("the set reads %v", grids)
	}
	if _, err := stage.World(said); err != nil {
		t.Fatal(err)
	}
}
