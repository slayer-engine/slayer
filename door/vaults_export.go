package door

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/slayer-engine/assets/oakland"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/session"
	"github.com/slayer-engine/slayer/session/placement"
	"github.com/slayer-engine/slayer/set"

	"github.com/slayer-engine/slayer/vaults/authoring"
	"github.com/slayer-engine/slayer/vaults/caprica"
)

const vaultsObjectFlag = "object"

// vaultsExport validates the export request and writes staged geometry or its voxel recipe.
func vaultsExport(ctx context.Context, build stamp, call pzm.Call, args []string) error {
	for _, flag := range []string{vaultsStoreFlag, vaultsAtFlag, vaultsPreviewFlag} {
		if call.Given(flag) {
			return fmt.Errorf("vaults export: --%s belongs to inspection", flag)
		}
	}
	target := call.Value(vaultsOutFlag)
	view := call.Value(vaultsCameraFlag)
	if len(args) != 1 || !isVaultDocument(args[0]) || target == "" || view == "" {
		return fmt.Errorf("vaults export: needs one FILE.yaz, --camera NAME and --out FILE.glb")
	}
	object := call.Value(vaultsObjectFlag)
	switch strings.ToLower(filepath.Ext(target)) {
	case ".glb":
	case ".nvdb":
		if object == "" {
			return fmt.Errorf("vaults export: .nvdb needs --object with a named voxel recipe placement")
		}
	default:
		return fmt.Errorf("vaults export: output must end in .glb or .nvdb")
	}
	if call.DryRun() {
		_, err := fmt.Fprintf(call.Out(), "would export view %q of %s to %s\n", view, args[0], target)
		return err
	}
	doc, file, err := authoring.OpenYAZ(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	read, data, camera, err := caprica.RenderSource(doc, view)
	if err != nil {
		return err
	}
	world, _ := read.World()
	if strings.EqualFold(filepath.Ext(target), ".nvdb") {
		return exportVoxelRecipe(call.Out(), target, world.Voxels(), object)
	}
	bundle, err := bundleBytes(file)
	if err != nil {
		return err
	}
	wanted, err := job.StillFromBundle(args[0], read, data, bundle)
	if err != nil {
		return err
	}
	wanted, err = wanted.With(job.CameraName(camera))
	if err != nil {
		return err
	}
	staged, err := session.Open(ctx, wanted, build.hillside())
	if err != nil {
		return err
	}
	defer staged.Close()
	geometry, err := staged.ExportInstances(0, object)
	if err != nil {
		return err
	}
	meshes := exportMeshes(geometry)
	if len(meshes) == 0 {
		return fmt.Errorf("vaults export: view %q has no finite triangle geometry matching %q", view, object)
	}
	metres := world.Unit()
	if metres == 0 {
		metres = 1
	}
	if err := writeExchangeFile(target, func(out io.Writer) error {
		return oakland.WriteGLB(out, view, meshes, metres)
	}); err != nil {
		return err
	}
	_, err = fmt.Fprintf(call.Out(), "wrote %s (%d mesh batches); static geometry and flat colours\n", target, len(meshes))
	return err
}

// exportMeshes converts staged batches to Oakland meshes with their placements.
func exportMeshes(geometry placement.StagedInstances) []oakland.ExportMesh {
	batches := geometry.Batches
	meshes := make([]oakland.ExportMesh, 0, len(batches))
	for i, batch := range batches {
		name := fmt.Sprintf("surface %d", i+1)
		if batch.Authored {
			name = batch.Author.Name
		}
		display := batch.Mesh
		if display == nil || len(display.Vertices) == 0 {
			continue
		}
		mesh := oakland.ExportMesh{
			Name: name, Colour: display.Vertices[0].Colour,
			Indices: display.Indices, Places: batch.Places,
			Positions: make([]maths.Vec, len(display.Vertices)),
			Normals:   make([]maths.Vec, len(display.Vertices)),
		}
		for j, vertex := range display.Vertices {
			mesh.Positions[j], mesh.Normals[j] = vertex.Position, vertex.Normal
		}
		meshes = append(meshes, mesh)
	}
	return meshes
}

// writeExchangeFile publishes a complete new file, leaving existing paths alone.
func writeExchangeFile(path string, write func(io.Writer) error) error {
	part, err := os.CreateTemp(filepath.Dir(path), ".oakland-exchange-*")
	if err != nil {
		return err
	}
	defer os.Remove(part.Name())
	if err := write(part); err != nil {
		part.Close()
		return err
	}
	if err := part.Close(); err != nil {
		return err
	}
	return os.Link(part.Name(), path)
}

// exportVoxelRecipe exports the selected continuous voxel object and refuses an absent selection.
func exportVoxelRecipe(out io.Writer, target string, parts []set.Voxels, object string) error {
	for _, part := range parts {
		if part.Name() != object && "scene.world.voxels/"+part.Name() != object {
			continue
		}
		field, bounds, err := part.LevelSet()
		if err != nil {
			return err
		}
		if err := writeExchangeFile(target, func(file io.Writer) error {
			return oakland.WriteNanoVDB(file, part.Name(), field, bounds, part.CellSize())
		}); err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "wrote %s (part-local level set in metres)\n", target)
		return err
	}
	return fmt.Errorf("vaults export: no voxel recipe placement named %q", object)
}
