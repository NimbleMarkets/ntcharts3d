# Scalar volume analysis

Use a Field with borrowed x-fastest float64 values and an optional validity
mask. A Grid gives the centre of sample zero, three orthonormal axis directions,
positive sample spacing and integer dimensions. All distances are in the caller's
units. Grid.World and Grid.Local convert between index and world coordinates.

Statistics uses population standard deviation and sums whole voxel volumes.
Histogram includes the right endpoint in its last bin. Profile interpolates
between two world positions. MIP returns scalar values along the chosen axis.
A Window only defines display endpoints. No operation rewrites the input.

Threshold, Grow, Brush and Smooth return new binary masks. Components labels
six-connected regions in first-voxel order. Resample assumes both grids are in
one coordinate system. Bricks bounds each payload and supports cancellation.
The receiver must release each tile before advancing. The limit excludes
renderer resources, staging buffers and temporary allocations.

Run `go test ./volume`. This package uses only the standard library.

Registration.Map aligns an ordered pair of landmark triples. The caller
supplies points in each grid's world coordinates and a residual tolerance.
It returns the repositioned grid for Resample. It leaves the field immutable.
