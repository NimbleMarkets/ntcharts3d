# Scalar volume analysis

Import `github.com/NimbleMarkets/ntcharts3d/volume` for analysis with only
the Go standard library. See the [runnable slab example](example_test.go)
and the separate [chart rendering guide](../API.md#volume-series).

Use a Field with borrowed x-fastest float64 values and an optional validity
mask. A Grid gives the centre of sample zero, three orthonormal axis directions,
positive sample spacing and integer dimensions. All distances are in the caller's
units. Grid.World and Grid.Local convert between index and world coordinates.

Statistics uses population standard deviation and sums whole voxel volumes.
Histogram includes the right endpoint in its last bin. Profile interpolates
between two world positions. MIP returns scalar values along the chosen axis.
A Window only defines display endpoints. No operation rewrites the input.

## Masks and registration

`Threshold` includes both limits. `Grow` selects the six-connected region
containing a seed. `Brush` paints or erases a sphere in world units, and
`Smooth` takes one spacing-weighted vote among valid neighbours.
Each returns a new mask. `Grid.Components` labels six-connected regions
in first-voxel order with uint32 IDs and reserves zero for background.
`Resample` copies byte labels by nearest centre between grids in a common
world frame. Samples outside the source get zero.

Registration.Map aligns a pair of corresponding landmark triples by the
rigid motion that fits them best, in the least-squares sense. The caller
supplies points in each grid's world coordinates and a residual tolerance.
It returns the repositioned grid for Resample. The field is unchanged.
Registration JSON uses `from`, `to` and `tolerance` in the same unit.

## Spatial sampling

`Field.SampleAt` and `Field.SamplePoints` take world coordinates and either
`Trilinear` or `Nearest`. Check each returned sample's `Valid` flag. Trilinear
interpolation requires all neighbours with nonzero weights to be valid.
Nearest sampling extends to the outer half cells. A valid value can be zero.

`Patch` copies an odd-sized region around the nearest sample, including its
geometry, starting index and validity mask. `BoxStatistics` works in world
axes, includes centres on the boundary and uses full side lengths.
`Gradient` computes centred differences per world unit. A missing neighbour
invalidates that component and the magnitude. `RadialProfile` groups centres
into spherical shells. `Percentiles` sorts a private copy of valid samples,
optionally restricted to a mask, and interpolates ranks from 0 to 100.

## Sections and slabs

`NewPlane` takes a centre, perpendicular right and down vectors, sample
dimensions and a square pixel size. `Grid.SlicePlane` fits a grid slice to a
requested longest edge. Its corners are the slice's first and last sample
centres, and its pixels are square to the nearest whole sample. `Grid.OrthogonalPlanes` gives XY, XZ and YZ planes
through a common point in world space. `Plane.World(x, y)` locates a sample
centre, with the origin at column and row zero.

Read a whole plane with `Field.Reslice` or stream rows with `Field.PlaneRow`.
For a slab, use `Field.Slab` with `Minimum`, `Maximum` or `Mean`. Samples run
from one face to the other along the normal. Each result bin contains the
aggregate and number of valid contributors. Zero count means no data.
Width times height times steps must fit `MaxSamples`. The [example](sampling_test.go)
uses a linear field with unequal spacing and rotated axes.

`Grid.SliceOutline` extracts a four-neighbour binary boundary on one slice.
`Grid.ProjectedSpan` includes the outer half cells. `Grid.BricksBackToFront`
orders bricks for parallel rays using their world direction. This order
does not guarantee correct blending for perspective rays.

## Limits and traversal

`MaxSamples` is 67,108,864. A dense float64 field at that limit uses
512 MiB for values alone. `Grid.Bricks` and `Grid.BricksBackToFront`
visit the same tiles, including short edge tiles, and check cancellation
between callbacks. The budget covers sample bytes per tile. Finish using
each payload before advancing and account separately for masks, temporary
allocations, staging buffers and renderer resources. Traversal does not
remove the grid size limit.

Run `go test ./volume` to exercise the analysis package.
