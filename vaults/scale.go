package vaults

import "slices"

// Scale identifies a tier in the Vaults scale ladder. It is reference
// metadata independent of identity and parentage. Scopes can skip tiers
// or nest within one tier, such as a planetary body and its moon.
type Scale string

const (
	ScaleUniverse            Scale = "universe"
	ScaleSupercluster        Scale = "supercluster"
	ScaleLocalCluster        Scale = "local-cluster"
	ScaleGalaxy              Scale = "galaxy"
	ScaleStellarNeighborhood Scale = "stellar-neighborhood"
	ScaleLocallyBoundSystem  Scale = "locally-bound-system"
	ScalePlanetaryBody       Scale = "planetary-body"
	ScaleTerrestrial         Scale = "terrestrial"
	ScaleLocale              Scale = "locale"
	ScaleParque              Scale = "parque"
	ScaleSitcom              Scale = "sitcom"
	ScaleRonin               Scale = "ronin"
)

var scaleLadder = [...]Scale{
	ScaleUniverse,
	ScaleSupercluster,
	ScaleLocalCluster,
	ScaleGalaxy,
	ScaleStellarNeighborhood,
	ScaleLocallyBoundSystem,
	ScalePlanetaryBody,
	ScaleTerrestrial,
	ScaleLocale,
	ScaleParque,
	ScaleSitcom,
	ScaleRonin,
}

// ScaleLadder returns the tiers from broadest to finest.
func ScaleLadder() []Scale {
	return slices.Clone(scaleLadder[:])
}

// Rank returns the tier's zero-based position from the broad end of the
// ladder. The boolean is false for an unknown or unspecified tier.
func (s Scale) Rank() (int, bool) {
	index := slices.Index(scaleLadder[:], s)
	return index, index >= 0
}

// Valid reports whether s is a named tier.
func (s Scale) Valid() bool {
	_, ok := s.Rank()
	return ok
}
