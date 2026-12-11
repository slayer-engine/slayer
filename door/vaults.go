package door

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/vaults/authoring"
	"github.com/slayer-engine/slayer/vaults/caprica"
)

// isVaultDocument reports whether the path names a Vaults document.
func isVaultDocument(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".yaz")
}

// vaultStill reads a Vaults document into a still job and its camera name.
func vaultStill(path string, call pzm.Call) (job.Job, string, error) {
	for _, flag := range []string{"source-path", "still-camera", fetchTerrainFlag, refreshTerrainFlag} {
		if call.Given(flag) {
			return job.Job{}, "", fmt.Errorf("a Vaults draw does not support --%s", flag)
		}
	}
	view := call.Value("camera")
	if view == "" {
		return job.Job{}, "", fmt.Errorf("a Vaults draw requires --camera with a named Vaults view")
	}
	if call.Given("at") {
		at, err := time.ParseDuration(call.Value("at"))
		if err != nil || at != 0 {
			return job.Job{}, "", fmt.Errorf("a Vaults draw supports only the authored scene epoch (--at 0s)")
		}
	}
	// OpenYAZ refuses an archive over the cap before reading it, and the
	// document reads its files from the open file as the view asks.
	doc, file, err := authoring.OpenYAZ(path)
	if err != nil {
		return job.Job{}, "", err
	}
	defer file.Close()
	scene, data, camera, err := caprica.RenderSource(doc, view)
	if err != nil {
		return job.Job{}, "", fmt.Errorf("%s: %w", path, err)
	}
	bundle, err := bundleBytes(file)
	if err != nil {
		return job.Job{}, "", fmt.Errorf("%s: %w", path, err)
	}
	wanted, err := job.StillFromBundle(path, scene, data, bundle)
	return wanted, camera, err
}

// bundleBytes is the open archive whole, as the job keeps it to digest
// and to copy beside its outputs, read from the same open file and held
// to the archive cap.
func bundleBytes(file *os.File) ([]byte, error) {
	limit := int64(authoring.MaxArchiveBytes + one)
	data, err := io.ReadAll(io.NewSectionReader(file, nothing, limit))
	if err != nil {
		return nil, err
	}
	if len(data) > authoring.MaxArchiveBytes {
		return nil, fmt.Errorf("the archive grew past %d bytes as it was "+
			"read", authoring.MaxArchiveBytes)
	}
	return data, nil
}

// refuseVaultOverwrite fails if an output would overwrite the source document.
func refuseVaultOverwrite(run runner) error {
	archive, _ := os.Stat(run.given)
	for _, output := range []string{run.at.picture, run.at.raw, run.at.stood} {
		if output == "" {
			continue
		}
		if info, err := os.Stat(output); filepath.Clean(output) == filepath.Clean(run.given) ||
			(err == nil && archive != nil && os.SameFile(info, archive)) {
			return fmt.Errorf("a Vaults draw output would overwrite its input archive %s", run.given)
		}
	}
	return nil
}
