package named

import "github.com/slayer-engine/scrith/scene/thing"

// The washed sand through the early crossing stays open between staggered
// shorter and taller columns. The west turn has its own gate and foreground
// fronds, placed outside the band reserved for the mollusc response.
var rapPursuitKelpColumns = []shelfGrowth{
	{shelfSite{192.8, 254.5, .64}, "moderate"},
	{shelfSite{199.2, 265.7, .69}, "moderate"},
	{shelfSite{203.5, 254.65, .59}, "moderate"},
	{shelfSite{204.6, 265.9, .75}, "moderate"},
	{shelfSite{179.0, 263.5, .70}, "moderate"},
	{shelfSite{186.6, 265.1, .75}, "moderate"},
	{shelfSite{191.8, 267.2, .67}, "moderate"},
	{shelfSite{182.7, 273.4, .66}, "moderate"},
	{shelfSite{216.2, 279.7, .68}, "moderate"},
	{shelfSite{228.0, 277.0, .66}, "moderate"},
}

// stageMosasaurRapPursuitKelp stages the pursuit-lane kelp columns onto bed.
func stageMosasaurRapPursuitKelp(bed thing.Thing) (shelfMover, error) {
	return shelfPlantSites(bed, rapPursuitKelpColumns)
}
