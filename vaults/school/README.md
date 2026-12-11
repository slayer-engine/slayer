# School staging model

A school is a box in its own static reference frame. Water occupies the box in
horizontal layers with independently specified absorption coefficients in inverse
meters.

Each fish locket holds a pure-absorption cuboid in meters, seeded by its world, school
path, fish key, and recipe version. The version affects generation. Identity follows the
path and key. Fish boxes occupy separate X intervals and use half-open faces. This
bounds density at every point to at most one fish. The model has zero emission and
scattering.

For each layer, the caller certifies a range of in-layer path lengths for **every** ray
in the query footprint, including filter and motion support. For the lower optical depth
sum, multiply each minimum length by its water coefficient. For the upper sum, multiply
each maximum length by the water plus fish coefficients.

Beer–Lambert transmittance decreases with optical depth, so the two sums bound each
ray's transmittance and any normalized, nonnegative weighted mean of those rays.
Arithmetic encloses all rounding, including the exponential. A missing path proof, an
edited overlay, or a budget failure gives an unknown answer. A valid enclosure wider
than the requested tolerance asks the caller to refine. Camera projection and arbitrary
refracted, reflected or scattered paths require separate proof.

A frame loads only its overlay. Accepted aggregate queries construct no fish.
Refinement can look up each relevant procedural fish independently, and the
Vault holds those lookups until eviction. Finish staging before mutating the
frame's loaded overlay. Committed edits are loaded by newly opened frames.
Conservative geometry for edited fish and compensation for altered density
remain open. The package supplies no cross-frame cache.
