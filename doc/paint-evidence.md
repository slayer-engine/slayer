# Measuring a painted job

Use a built `slayer` binary and `--fresh`. A cache hit is not a measurement. Keep the same job inputs, worker count, binary and output hashes with both runs.

```sh
SLAYER_PAINT_EVIDENCE="$PWD/proof" slayer draw job.yaml --fresh --replace
python3 tools/paint-peak.py peak.json -- slayer draw job.yaml --fresh --replace
```

The first run writes one `frame-*` directory per painted render, not per output encoder. Its `metrics.json` names the files and gives elapsed wall-clock nanoseconds for the stages that actually ran. Repeated calls to the same stage are summed. Capture includes reference tracing; planning includes preparation of the immutable samplers. Render measures the final painted render path, not output encoding. The timings need not sum to total job wall time: scene loading, staging and evidence serialization are separate. No stage entry means the stage was not measured, not that its elapsed time was zero. An ordinary unpainted job does not create paint evidence.

Each `references-*.jsonl.gz` contains the actual samples handed to preparation, one JSON object per texel in row-major order. Dimensions, visible/distant layer and file name are in the manifest. Kind distinguishes missing, sky and surface. Sky's infinite depth is JSON `null`. `Hit.Available` says which optional channels were captured. If radiance was captured, the accompanying PNG is a clamped sRGB preview; use JSONL for linear HDR values. A stroke list is the ordered slice reported by its planner, not a reconstruction from the final image. A hand with no planner may have no list.

Peak RSS is measured in a second invocation. The wrapper unsets `SLAYER_PAINT_EVIDENCE`, starts a fresh child and obtains its high-water mark from `wait4`, converting Linux KiB or macOS bytes to bytes. This does not include the proof writer's retained reference arrays. Invoke the renderer directly (not `go run` or a pipeline). An exit status other than zero is recorded and propagated; do not use a failed run as proof. A matched ordinary trace can use the same external runner for wall time and memory without inserting instrumentation into the ordinary render path.
