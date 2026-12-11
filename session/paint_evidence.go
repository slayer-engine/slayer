package session

import (
	"context"
	"os"

	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/trace"
)

// renderPaintWithEvidence is reached only for a painted job. The usual ray3d
// route does not read the environment, start a timer or retain a reference.
func renderPaintWithEvidence(ctx context.Context, req trace.PaintRequest, paint trace.Paint) (*frame.Frame, error) {
	dir := os.Getenv("SLAYER_PAINT_EVIDENCE")
	if dir == "" {
		return trace.RenderPaint(ctx, req, paint)
	}
	ctx, evidence := trace.WithPaintEvidence(ctx)
	pic, err := trace.RenderPaint(ctx, req, paint)
	if err != nil {
		return nil, err
	}
	if _, err = evidence.Write(dir, req.Size, req.At); err != nil {
		return nil, err
	}
	return pic, nil
}
