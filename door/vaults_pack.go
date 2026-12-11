package door

// vaults pack and vaults unpack turn a bundle folder into a .yaz and a
// .yaz into a folder, by vaults/authoring and vaults/caprica. The format
// and its checks are there; this file reads the call, writes in place,
// says what pack left out, and says the dry run.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/slayer-engine/slayer/vaults/authoring"
	"github.com/slayer-engine/slayer/vaults/caprica"
)

// The words vaults takes first, ahead of a document it would inspect.
const (
	vaultsPackWord   = "pack"
	vaultsUnpackWord = "unpack"
)

// vaultsPacked packs the folder the call names into the archive --out
// names, or says what it would pack. What it leaves out, dotfiles,
// dot-folders and the archive itself, it says to skipped, a line each.
func vaultsPacked(call pzm.Call, args []string, skipped io.Writer) error {
	if len(args) != one || !call.Given(vaultsOutFlag) || inspecting(call) {
		return errors.New("vaults pack: needs one folder and --out " +
			"FILE.yaz, and none of the inspection flags")
	}
	folder, out, err := packPaths(args[nothing], call.Value(vaultsOutFlag))
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("vaults pack: %w", err)
	}
	defer root.Close()
	doc, err := gathered(root.FS(), folder, out, skipped)
	if err != nil {
		return err
	}
	if call.DryRun() {
		_, err := fmt.Fprintf(call.Out(), "would pack %d files from %s "+
			"into %s\n", len(doc.Files), folder, out)
		return err
	}
	return packInto(out, doc, root.FS())
}

// packPaths is the folder and the archive pack is given, made absolute,
// refusing an archive that is not a .yaz.
func packPaths(folder, out string) (string, string, error) {
	folder, err := filepath.Abs(folder)
	if err == nil {
		out, err = filepath.Abs(out)
	}
	if err != nil {
		return "", "", err
	}
	if !isVaultDocument(out) {
		return "", "", fmt.Errorf("vaults pack: --out %s must name a .yaz", out)
	}
	return folder, out, nil
}

// gathered is the folder gathered for packing, leaving out the archive
// when it is inside the folder, with every when held to its scene; what
// was left out is said to skipped.
func gathered(source fs.FS, folder, out string, skipped io.Writer) (authoring.Document, error) {
	var leave []authoring.AssetPath
	if inside, err := filepath.Rel(folder, out); err == nil &&
		!strings.HasPrefix(inside, "..") {
		leave = append(leave, authoring.AssetPath(filepath.ToSlash(inside)))
	}
	doc, left, err := authoring.Gather(source, leave...)
	if err != nil {
		return authoring.Document{}, fmt.Errorf("vaults pack: %s: %w", folder, err)
	}
	for _, name := range left {
		if _, err := fmt.Fprintf(skipped, "vaults pack: skipped %s\n", name); err != nil {
			return authoring.Document{}, err
		}
	}
	if err := caprica.CheckShots(doc); err != nil {
		return authoring.Document{}, fmt.Errorf("vaults pack: %s: %w", folder, err)
	}
	return doc, nil
}

// packInto writes the archive beside out, reads it back as a draw reads
// it, every file through, and only then puts it in out's place.
func packInto(out string, doc authoring.Document, source fs.FS) error {
	part, err := os.CreateTemp(filepath.Dir(out),
		filepath.Base(out)+".*"+partSuffix)
	if err != nil {
		return err
	}
	defer os.Remove(part.Name())
	err = authoring.EncodeYAZ(part, doc, source)
	if err == nil {
		err = checkPacked(part)
	}
	if closeErr := part.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("vaults pack: %w", err)
	}
	if err := os.Chmod(part.Name(), fileMode); err != nil {
		return err
	}
	return os.Rename(part.Name(), out)
}

// checkPacked reads a written archive back and every file in it through.
func checkPacked(part *os.File) error {
	info, err := part.Stat()
	if err != nil {
		return err
	}
	doc, err := authoring.DecodeYAZ(part, info.Size())
	if err != nil {
		return err
	}
	return doc.Verify()
}

// vaultsUnpacked writes the archive the call names into the folder it
// names, whole or not at all, or says what it would unpack. The folder
// must be absent or empty.
func vaultsUnpacked(call pzm.Call, args []string) error {
	if len(args) != pair || call.Given(vaultsOutFlag) || inspecting(call) {
		return errors.New("vaults unpack: needs one .yaz and one folder, " +
			"and no flags but --dry-run")
	}
	archive, folder := args[nothing], args[one]
	if err := authoring.CheckUnpackFolder(folder); err != nil {
		return fmt.Errorf("vaults unpack: %w", err)
	}
	doc, file, err := authoring.OpenYAZ(archive)
	if err != nil {
		return fmt.Errorf("vaults unpack: %w", err)
	}
	defer file.Close()
	if call.DryRun() {
		_, err := fmt.Fprintf(call.Out(), "would unpack %d files from %s "+
			"into %s\n", len(doc.Files), archive, folder)
		return err
	}
	if err := authoring.UnpackFolder(doc, folder); err != nil {
		return fmt.Errorf("vaults unpack: %w", err)
	}
	return nil
}

// inspecting is whether the call gives a flag only inspection takes.
func inspecting(call pzm.Call) bool {
	return call.Given(vaultsCameraFlag) || call.Given(vaultsStoreFlag) ||
		call.Given(vaultsAtFlag) || call.On(vaultsPreviewFlag)
}
