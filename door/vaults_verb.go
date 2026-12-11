package door

// vaults queries one authored camera of a Caprica Vaults document
// against a vault database, by the vaults/inspect package, and prints
// the result as JSON. It does not render or stage fish meshes. Its
// words pack and unpack make a .yaz from a folder and a folder from a
// .yaz. With --dry-run it says what it would do and touches nothing.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/slayer/vaults/inspect"
)

// The flags vaults takes.
const (
	vaultsCameraFlag  = "camera"
	vaultsStoreFlag   = "store"
	vaultsAtFlag      = "at"
	vaultsPreviewFlag = "orbital-preview"
	vaultsOutFlag     = "out"
)

// vaultsHelp is vaults's page.
const vaultsHelp = `# vaults

slayer vaults DOCUMENT.yaz --camera NAME --store ABSOLUTE
    [--at DURATION] [--orbital-preview]
slayer vaults pack FOLDER --out FILE.yaz
slayer vaults unpack FILE.yaz FOLDER
slayer vaults export FILE.yaz --camera NAME --out FILE.glb [--object NAME]
slayer vaults export FILE.yaz --camera NAME --out FILE.nvdb --object NAME

Inspects the Caprica Vaults catalogue prototype: queries one authored
Caprica camera of DOCUMENT.yaz against the bbolt database at --store, an
absolute path, made if it is not there. --at is the elapsed scene time,
for example 1h. --orbital-preview translates body-attached catalogue
metadata along the native orbit.

Reports catalogue metadata and scope visits as JSON; it does not render or
stage fish meshes.

## pack

A .yaz is a zip archive: yaz.yaml, the authoring document, at its root,
and the bundle's files beside it at their virtual paths. pack reads
FOLDER/yaz.yaml, written without a files list, takes every regular file
under FOLDER beside it, lists each with its SHA-256 under files, and
checks the document as reading a .yaz would. It writes the archive beside
FILE.yaz, reads it back, every file through, and only then puts it in
FILE.yaz's place. The same folder packs to the same bytes. A link or
other special file is refused.

## unpack

pack leaves out dotfiles, dot-folders and FILE.yaz itself when it is in
FOLDER, and says each on standard error. Every view's when is written
over the scene it names and read as a draw reads it, so a when the scene
keys would refuse never packs.

unpack writes FILE.yaz's yaz.yaml, without its files list, and each of
its files into a new folder beside FOLDER, gathers it again, and only
then renames it to FOLDER, which must be absent or empty. A failed
unpack leaves nothing. The bundle can then be edited and packed again.

## export

Exports staged static geometry and flat colours as GLB. --object selects
a named placement. A NanoVDB-enabled build can export one named voxel
recipe as an uncompressed float level set in part-local metres. Both forms
require an authored view and write a new file.
`

// vaulting is the vaults verb's surroundings: where pack says what it
// left out, the environment's progress writer, standard error.
type vaulting struct {
	ctx     context.Context
	build   stamp
	skipped io.Writer
}

// declareVaults adds the vaults verb to the tool.
func declareVaults(made verbDeclarations, env Env) {
	vaulted := vaulting{skipped: env.progress, ctx: env.ctx, build: env.build}.run
	queries := verb.NewFacts(verb.WritesTo("the named vault database, "+
		"or the archive or folder pack and unpack name"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("vaults", verb.NoShort,
		"inspect the Caprica Vaults catalogue prototype", vaultsHelp,
		"Example_vaults", queries, vaulted,
		pzm.Value(vaultsCameraFlag, verb.NoShort, "authored camera name"),
		pzm.Value(vaultsStoreFlag, verb.NoShort,
			"absolute bbolt database path"),
		pzm.Value(vaultsAtFlag, verb.NoShort,
			"elapsed scene time, for example 1h"),
		pzm.Switch(vaultsPreviewFlag, verb.NoShort, "translate "+
			"body-attached catalogue metadata along the native orbit"),
		pzm.Value(vaultsOutFlag, verb.NoShort, "output file for pack or export"),
		pzm.Value(vaultsObjectFlag, verb.NoShort, "export only the named object"))
}

// vaulted packs or unpacks where the first word says so, and otherwise
// queries the document given, or says what it would do.
func (at vaulting) run(call pzm.Call) error {
	args := call.Args()
	if len(args) > nothing {
		switch args[nothing] {
		case vaultsPackWord:
			return vaultsPacked(call, args[one:], at.skipped)
		case vaultsUnpackWord:
			return vaultsUnpacked(call, args[one:])
		case "export":
			return vaultsExport(at.ctx, at.build, call, args[one:])
		}
	}
	if call.Given(vaultsObjectFlag) {
		return errors.New("vaults: --object belongs to export")
	}
	if call.Given(vaultsOutFlag) {
		return errors.New("vaults: --out belongs to pack or export")
	}
	request, err := vaultsRequest(call)
	if err != nil {
		return err
	}
	if call.DryRun() {
		return vaultsWould(call.Out(), request)
	}
	return inspect.Run(*request, call.Out())
}

// vaultsRequest is the query the call asks for, refused where it does
// not name one .yaz, a camera and an absolute store, or gives a time
// that is not a duration.
func vaultsRequest(call pzm.Call) (*inspect.Request, error) {
	args := call.Args()
	if len(args) != 1 || !call.Given(vaultsCameraFlag) ||
		!call.Given(vaultsStoreFlag) {
		return nil, errors.New("vaults: needs one .yaz, --camera and an " +
			"absolute --store")
	}
	name, err := filepath.Abs(args[0])
	if err != nil {
		return nil, err
	}
	var at time.Duration
	if call.Given(vaultsAtFlag) {
		at, err = time.ParseDuration(call.Value(vaultsAtFlag))
		if err != nil {
			return nil, fmt.Errorf("vaults: --%s: %w", vaultsAtFlag, err)
		}
	}
	if !filepath.IsAbs(call.Value(vaultsStoreFlag)) {
		return nil, errors.New("vaults: --store must be an absolute path")
	}
	return &inspect.Request{Document: name,
		Camera: call.Value(vaultsCameraFlag),
		Store:  call.Value(vaultsStoreFlag), At: at,
		OrbitalPreview: call.On(vaultsPreviewFlag)}, nil
}

// vaultsWould says what the request would query, and the time and mode
// where the preview is asked for.
func vaultsWould(out io.Writer, request *inspect.Request) error {
	if request.OrbitalPreview {
		_, err := fmt.Fprintf(out, "would inspect %s with camera %s using "+
			"%s at %s in orbital preview\n", request.Document,
			request.Camera, request.Store, request.At)
		return err
	}
	_, err := fmt.Fprintf(out, "would inspect %s with camera %s using %s\n",
		request.Document, request.Camera, request.Store)
	return err
}
