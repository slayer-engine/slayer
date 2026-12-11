package gpu

import (
	"encoding/binary"
	"math"

	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
)

// skyOf is the world's sky as the kernel reads it to light surfaces:
// a sampled table of it, a float4 a cell, row by row. the kernel's
// sky_at reads it as sky.Table does. with no sky, a table of none.
func (encoded *scene) skyOf(world *thing.World) {
	sampled := sky.NewTable(world.Sky)
	table := make([]byte, 0, sampled.CellCount()*16)
	for light := range sampled.Cells() {
		for _, part := range []float64{light.R, light.G, light.B, 0} {
			table = binary.LittleEndian.AppendUint32(table,
				math.Float32bits(float32(part)))
		}
	}
	encoded.sky = packer{bytes: table}
}
