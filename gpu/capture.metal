// capture names what each of a list of rays meets first, for a paint
// capture: no light, no shading, only the hit. A ray is six numbers in the
// rays buffer, its start and its way, as a lens's rays are; a sample is
// fifteen:
//
//   0      the distance along the way, or nowhere for a ray that met nothing
//   1      what it met: 0 nothing, 1 a sphere or plane, 2 a mesh, 3 a height
//          field or sea
//   2      which: the sphere's place among the spheres, or the mesh
//          instance's place among the instances
//   3-5    the hit's normal in the world, 6-8 a mesh's flat face normal
//   9-11   the hit in the thing's own space
//
//   12-14  the staged material reflectance
//
// The host turns a place into the staging number (scene.current).
kernel void capture(SLAYER_TRACE_ARGUMENTS) {
	World world = SLAYER_WORLD_INITIALIZER;
	uint2 pixel = uint2(at.x + origin.x, at.y + origin.y);
	device const float *ray = rays + (pixel.y * grid.x + pixel.x) * 6;
	float3 from = float3(ray[0], ray[1], ray[2]);
	float3 way = float3(ray[3], ray[4], ray[5]);
	Hit hit = first(world, from, way, 0);
	device float *sample = out + (at.y * grid.x + at.x) * 15;
	float kind = 0, which = -1;
	if (hit.material >= 0) {
		if (hit.standing >= 0) {
			kind = 2, which = float(hit.standing);
		} else if (hit.sphere_index >= 0) {
			kind = 1, which = float(hit.sphere_index);
		} else {
			kind = 3;
		}
	}
	sample[0] = hit.material >= 0 ? hit.distance : nowhere;
	sample[1] = kind, sample[2] = which;
	sample[3] = hit.normal.x, sample[4] = hit.normal.y, sample[5] = hit.normal.z;
	sample[6] = hit.flat.x, sample[7] = hit.flat.y, sample[8] = hit.flat.z;
	sample[9] = hit.local.x, sample[10] = hit.local.y, sample[11] = hit.local.z;
	float3 colour = hit.material < 0 ? float3(0) : world.materials[hit.material].colour.xyz;
	sample[12] = colour.x, sample[13] = colour.y, sample[14] = colour.z;
}
