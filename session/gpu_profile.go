package session

import (
	"fmt"
	"io"

	"github.com/slayer-engine/slayer/gpu"
)

// reportGPUProfile formats the completed measurement. It neither samples a
// clock nor renders; callers retain responsibility for obtaining real costs.
func reportGPUProfile(said io.Writer, measured gpu.Profile) {
	if measured.CaptureTexels > 0 {
		fmt.Fprintf(said, "paint capture: %d texels, wall %v (gpu %v)\n", measured.CaptureTexels, measured.CaptureWall, measured.CaptureGPU)
	}
	if measured.Device != "" {
		fmt.Fprintf(said, "gpu %s: encode %v, compile %v, "+
			"bake wall %v (gpu %v), dispatch/readback wall %v "+
			"(gpu %v), finish %v; input %d bytes, "+
			"sample output %d bytes\n",
			measured.Device, measured.Encode, measured.Compile,
			measured.BakeWall, measured.BakeGPU,
			measured.DispatchWall,
			measured.TraceGPU, measured.Finish,
			measured.InputBytes, measured.SampleBytes)
	}
	if measured.LampStoreBytes > 0 {
		fmt.Fprintf(said, "fast light: lamp-store: mist and smoke lit "+
			"from a lamp store of %d bytes, an approximation, not the "+
			"exact tracer's\n", measured.LampStoreBytes)
	}
	if measured.Restir {
		fmt.Fprintf(said, "fast light: restir: direct light from %d lamps by "+
			"reservoir resampling over a tree of %d nodes (tree %v, passes "+
			"wall %v, gpu %v), an approximation with noise, bias and lag, "+
			"not the exact tracer's; lamp-store and sky-looks are not "+
			"applied\n", measured.RestirLamps, measured.RestirNodes,
			measured.RestirTreeWall, measured.RestirWall, measured.RestirGPU)
	}
	if measured.SkyShared {
		fmt.Fprintln(said, "fast light: sky-looks: the sky's sixteen "+
			"looks shared among a pixel's rays, where the exact tracer "+
			"takes all at every ray")
	}
	if measured.LightingWall > 0 {
		fmt.Fprintf(said, "smoke lighting: wall %v (gpu %v)\n", measured.LightingWall, measured.LightingGPU)
	}
	if measured.PeakSampleBytes > 0 {
		fmt.Fprintf(said, "sample readback: peak Go band %d bytes; "+
			"Metal keeps a separate band\n",
			measured.PeakSampleBytes)
	}

	if measured.Native.Queries > 0 {
		counts := measured.Native
		fmt.Fprintf(said, "native closest: %d queries, %d candidates, "+
			"%d refined, %d software fallbacks\n", counts.Queries,
			counts.Candidates, counts.Refined, counts.Fallbacks)
	}

	if measured.AccelerationWall > 0 {
		fmt.Fprintf(said, "native hierarchy: wall %v (gpu %v)\n",
			measured.AccelerationWall, measured.AccelerationGPU)
	}
}
