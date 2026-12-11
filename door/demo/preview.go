package demo

import (
	"fmt"
	"time"

	"github.com/slayer-engine/slayer/interfaces/terminal"
)

// Preview is the settings of one first look: the picture's size and
// sampling, where it goes, and how its terminal cells are laid out.
type Preview struct {
	Width, Height, Rays int
	Output              string
	Cells               terminal.Size
	PixelAspect         float64
	Grace               time.Duration
	SampleBudget        int64
}

// CheckSamples bounds the supersampled CPU scratch image before allocation.
func (given Preview) CheckSamples(rays int) error {
	samples := int64(given.Width) * int64(given.Height)
	samples *= int64(rays) * int64(rays)
	if samples > given.SampleBudget {
		return fmt.Errorf("preview exceeds its sample budget; " +
			"reduce size or rays, or use the scene command")
	}
	return nil
}
