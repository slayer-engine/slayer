// Package hand makes the hands of a painting: the brushes the paint pass
// lays pigment with at each surface a ray meets.
//
// A world hand works in the world, not on the picture. It answers each
// hit from the reflectance of the surface there, what the surface is and
// not how brightly it is lit, and from where the hit lies in the world.
// Two views of the same place get the same mark.
//
// New binds a hand by its kind, a palette of pigments and a profile of
// numbers. Two kinds are built. The grid snaps each hit onto a world
// grid, paints the cell the palette's pigment nearest the surface's
// reflectance, and bevels its faces.
//
// Watercolor is a painting hand. It captures the visible reference,
// plans strokes from it, fixes each stroke to the surface it was planned
// on, and lays them at every hit in the hit's own surface space, with
// relief the scene lights. It takes seven controls, hardness, splay,
// density, intensity, rim, tooth and wobble, and cover.
//
// Its strokes are keyed by surface, so a moment portal beside it is
// refused. The other paint media are named and refused until built.
package hand
