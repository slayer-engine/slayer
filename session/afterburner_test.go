package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/slayer/job"
)

func TestAfterburnerStudioStakesEachOutletInSceneSpace(t *testing.T) {
	studio, err := filepath.Abs("testdata/afterburner-study.yaml")
	if err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(t.TempDir(), "flight.job.yaml")
	const head = `"$schema": https://github.com/janearc/slayer/schemas/job-v1.json
scene: {set: "`
	const rest = `"}
camera: {name: tail}
film: {width: 80, height: 64, rays: 1}
renderer: cpu
outputs: {picture: proof.png}
`
	if err := os.WriteFile(spec, []byte(head+studio+rest), 0600); err != nil {
		t.Fatal(err)
	}
	request, err := job.Read(spec)
	if err != nil {
		t.Fatal(err)
	}
	session, err := Open(context.Background(), request, Stamp{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	inspector, ok := session.source.(sceneInspector)
	if !ok {
		t.Fatal("real studio did not stage a world")
	}
	world, err := inspector.inspect(0)
	if err != nil {
		t.Fatal(err)
	}
	sockets := map[maths.Vec]int{}
	for _, volume := range world.Volumes {
		if _, ok := volume.Medium.(medium.Afterburner); !ok {
			continue
		}
		at := volume.Motion.At(0)
		sockets[at.Origin]++
		if at.Origin.Z > 10 && at.Orientation.Y.Dot(maths.ZAxis) < .999 {
			t.Fatal("airframe plume axis does not point aft")
		}
	}
	if len(sockets) != 6 {
		t.Fatalf("expected six installed exhaust outlets, got %v", sockets)
	}
	for at, count := range sockets {
		if count != 2 {
			t.Fatalf("expected halo and core at %v, got %d fields", at, count)
		}
	}
}
