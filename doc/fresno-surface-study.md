# Fresno surface study

This branch is a visual prototype for the 600-Jupiter-mass Fresno. It replaces
its old polygonal lava texture with smooth multi-scale light and dark fields and
sparse bright flecks. Those are artistic choices: they are not a model or proof
of convection, degenerate-matter decompression, impact flashes, plate motion,
water chemistry, magnetic fields, or aerosol transport. The pattern is static.

The original globe's normalized mean radiance is retained by the existing
texture construction; its detailed spectrum and local temperatures are not
physically measured. The world source still says the body is at 3000 K even
though its assumed radioactive heating has expired; another heat source is not
specified.

The visual inspiration is solar granulation and dark localized regions, not a
claim that Fresno is a star: https://science.nasa.gov/learn/heat/big-ideas/big-idea-3-2/.
Some white dwarf atmospheres have convective granulation, but these models use
different composition and temperatures: https://academic.oup.com/mnras/article/474/4/4660/4693862.
The degenerate silicate bodies and their unresolved internal structure are a
hypothesis of Mishra et al.: https://arxiv.org/html/2605.19241v2#S4.SS1.SSS1.

Sets opt in with `surface: mottled` on the generated lava drop; an omitted
surface keeps the existing plates. The appearance remains static and needs an
actual time model before its flecks can be called scintillation. The reference render uses a separate scene and does not represent a
single integrated final Caprica set.
