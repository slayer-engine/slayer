# Caprica's stellar wind: starting direction

The existing binary's stream, capture spiral and wake in
`caprica-binary/working-system.yaml` (in [Assets](https://github.com/slayer-engine/assets/tree/main/sets)) are hand-placed, fixed-epoch wisps.
They are visual effects, not a simulated stellar wind or proof of accretion.
Their colours and density are authored, and should stay labelled as such.

Bermudez-Bustamante and colleagues, [AGB winds in interacting binary stars](https://arxiv.org/abs/2002.02570v1)
(2020), model winds from a dusty asymptotic giant branch donor in a binary.

Their simulations show an inner spiral outflow and equatorial density excess
in the cases studied. Their donor, companion, wind driving and system
parameters are not Caprica's, so this is inspiration for an explorable
family of structures, not a fitted prediction for our stars. Its pinned
preprint is `bermudez-bustamante-2020-agb-winds` in `sources.yaml`; Slayer's
sources machinery supplies the fetch URL and verifies the downloaded bytes.

An initial procedural visual study can separate a broad donor outflow, a seeded wake,
and a concentrated stream around the companion. Shape, optical properties and brightness
should be explicit artistic choices. Placement should follow the binary's own
coordinates at the selected epoch, not the camera, and be reproducible across named
views.

It should not imply a self-consistent fluid simulation, a particular accretion rate, or
that a physical wind necessarily shines visibly. Record a system view and a close
companion view of the same authored effect; inspect continuity, density, contrast and
staging cost. Preserve the original hand-placed effect as a control. A future simulated
model needs its own equations, assumptions, sources and verification rather than being
inferred from the look.
