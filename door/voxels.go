package door

// voxels makes voxel assets. Its one word, carve, carves a .vox model
// from a spec and writes it; the work is in scene/voxel/carve, and the
// page with a worked spec is voxels-carve.md beside this file.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/scrith/scene/voxel/carve"
)

// voxelsOutFlag is the flag that names the file carve writes.
const voxelsOutFlag = "out"

// voxelsWords are the words voxels takes first.
var voxelsWords = []string{"carve"}

// voxelFileMode is who may read and write a carved file: its owner both,
// everyone else read, as any asset beside a set.
const voxelFileMode = 0o644

// voxelsHelp is voxels's page; voxels-carve.md beside this file has the
// whole spec and a worked one.
const voxelsHelp = `# voxels

slayer voxels carve SPEC.yaml --out FILE.vox [--dry-run]

Carves a .vox model from SPEC.yaml and writes it to --out, which may not
be the spec, replacing a file that is there whole: it writes beside it
and renames. The spec knows no things: dims [x, y, z] in cubes, z up; a
palette of srgb bytes by paint; ops in order, each a fill or a carve of
one box, ellipsoid, capsule or tube, optionally roughened by noise, a
fill with its paint; keep: grounded, which empties the cubes no face to
face path joins to the floor; and bands that paint the filled cubes by
height.

The same spec writes identical bytes on the same architecture; across
architectures only where gradient noise agrees, whose last bit is the
machine's. --dry-run carves and says what it would write, and writes
nothing.

A set places the file with world.voxels; the processor renderer draws
it. See door/voxels-carve.md for the spec and a worked one.
`

// voxelling is where the voxels verb works: the directory a relative
// path is taken from.
type voxelling struct {
	directory string
}

// declareVoxels adds the voxels verb to the tool.
func declareVoxels(made verbDeclarations, env Env) {
	facts := verb.NewFacts(verb.WritesTo("the .vox file --out names"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("voxels", verb.NoShort, "carve .vox assets from a spec",
		voxelsHelp, "Example_voxels", facts,
		voxelling{directory: env.directory}.run,
		pzm.Value(voxelsOutFlag, verb.NoShort,
			"carve: the .vox file to write"))
}

// run does the word the call begins with.
func (held voxelling) run(call pzm.Call) error {
	args := call.Args()
	if len(args) == nothing || args[nothing] != voxelsWords[nothing] {
		return voxelsRefusal(args)
	}
	return held.carve(call, args[one:])
}

// voxelsRefusal refuses a call with no word, or one voxels does not take,
// saying the words it does.
func voxelsRefusal(args []string) error {
	words := strings.Join(voxelsWords, ", ")
	if len(args) == nothing {
		return fmt.Errorf("voxels: no word given; the words are %s", words)
	}
	return fmt.Errorf("voxels: %s is not a word of voxels; the words are %s",
		args[nothing], words)
}

// carve carves the one spec named and writes the file --out names, or in
// a dry run says what it would write.
func (held voxelling) carve(call pzm.Call, args []string) error {
	out := call.Value(voxelsOutFlag)
	if len(args) != one || out == "" {
		return errors.New("voxels carve: needs one spec and --out FILE.vox")
	}
	spec := filepath.Clean(resolved(args[nothing], held.directory))
	target := filepath.Clean(resolved(out, held.directory))
	if spec == target {
		return fmt.Errorf("voxels carve: --out %s is the spec itself", out)
	}
	source, err := os.ReadFile(spec)
	if err != nil {
		return fmt.Errorf("voxels carve: %w", err)
	}
	data, file, err := carve.Bytes(source)
	if err != nil {
		return fmt.Errorf("voxels carve: %s: %w", args[nothing], err)
	}
	model := file.Models[nothing]
	said := fmt.Sprintf("%s: %d by %d by %d cubes, %d filled, %d bytes", out,
		model.Size[0], model.Size[1], model.Size[2], len(model.Voxels),
		len(data))
	if call.DryRun() {
		_, err = fmt.Fprintln(call.Out(), "would write "+said)
		return err
	}
	if err := carvedInPlace(target, data); err != nil {
		return fmt.Errorf("voxels carve: %w", err)
	}
	_, err = fmt.Fprintln(call.Out(), "wrote "+said)
	return err
}

// carvedInPlace writes data to a new file in target's folder and renames
// it to target, so target is the old file or the new one whole and never a
// part; on a failure the new file is taken away and target is as it was.
func carvedInPlace(target string, data []byte) error {
	made, err := os.CreateTemp(filepath.Dir(target), ".carving-*.vox")
	if err != nil {
		return err
	}
	_, err = made.Write(data)
	if err == nil {
		err = made.Chmod(voxelFileMode)
	}
	if closed := made.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = os.Rename(made.Name(), target)
	}
	if err != nil {
		os.Remove(made.Name()) //nolint:errcheck // the failure said is err
	}
	return err
}
