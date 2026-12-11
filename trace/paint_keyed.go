package trace

import "fmt"

// surfaceKeyed is a hand that keeps state by SurfaceID, as a painting
// hand's strokes are. A SurfaceID is the staging order of one staged
// world, so the state holds only within that world. The hand says so
// with a method, which the tracer asks without knowing the hand.
type surfaceKeyed interface {
	KeyedBySurface() bool
}

// refuseKeyedMoments refuses a moment portal, in a portal or a lens
// region, beside a hand that keeps state by SurfaceID. A portal's moment
// is another staged world, whose surfaces are numbered afresh, so the
// hand's state would be read against the wrong surfaces. The error names
// the first such hand.
func (p Paint) refuseKeyedMoments() error {
	if !p.hasMomentCrossing() {
		return nil
	}
	for i, spec := range p.Hands {
		if keyed, is := spec.Hand.(surfaceKeyed); is && keyed.KeyedBySurface() {
			return fmt.Errorf("trace: a moment portal cannot sit beside "+
				"hand %d (%q), which keeps its strokes by surface", i+1,
				spec.Name)
		}
	}
	return nil
}

// hasMomentCrossing is whether any portal side or lens region start
// names a moment.
func (p Paint) hasMomentCrossing() bool {
	for _, portal := range p.Portals {
		if portal.Front.Moment != nil || portal.Back.Moment != nil {
			return true
		}
	}
	for _, region := range p.Regions {
		if region.Start.Moment != nil {
			return true
		}
	}
	return false
}
