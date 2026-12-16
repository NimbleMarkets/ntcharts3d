package volume

import "context"

// Brick describes a non-overlapping piece of the grid. Start is relative to
// the full field. Grid.Origin is the world position of this brick's first voxel.
type Brick struct {
	Grid
	Start Index
}

// Bricks sends one tile at a time in increasing z,y,x order. The callback
// must finish using a tile before it returns. budget is a voxel payload limit
// in bytes, excluding the device's fixed costs and upload staging buffers.
func (g Grid) Bricks(ctx context.Context, budget int64, bytesPerSample, maxEdge int, visit func(Brick) error) error {
	return g.bricks(ctx, budget, bytesPerSample, maxEdge, [3]bool{}, visit)
}

// BricksBackToFront visits the same tiles as Bricks, farthest first for
// parallel rays travelling in direction in world space: each axis is walked
// against its ray component. The tiles do not depend on the direction, so a
// tile kept from one traversal is the same tile in the next.
func (g Grid) BricksBackToFront(ctx context.Context, budget int64, bytesPerSample, maxEdge int, direction Point, visit func(Brick) error) error {
	if !validPoint(direction) || direction == (Point{}) {
		return ErrInvalid
	}
	var reverse [3]bool
	for i, a := range g.Axes {
		reverse[i] = dot(a, direction) > 0
	}
	return g.bricks(ctx, budget, bytesPerSample, maxEdge, reverse, visit)
}

func (g Grid) bricks(ctx context.Context, budget int64, bytesPerSample, maxEdge int, reverse [3]bool, visit func(Brick) error) error {
	if ctx == nil || g.Count() == 0 || bytesPerSample < 1 || budget < int64(bytesPerSample) || maxEdge < 1 || visit == nil {
		return ErrInvalid
	}
	left := budget / int64(bytesPerSample)
	var step Index
	for a, n := range g.Size {
		step[a] = int(min(int64(min(n, maxEdge)), left))
		left /= int64(step[a])
	}
	// Tiles are cut from index zero whatever the order, so only the order
	// of a reversed axis changes: its short last tile comes first.
	var count Index
	for a, n := range g.Size {
		count[a] = (n + step[a] - 1) / step[a]
	}
	var t Index
	for t[2] = 0; t[2] < count[2]; t[2]++ {
		for t[1] = 0; t[1] < count[1]; t[1]++ {
			for t[0] = 0; t[0] < count[0]; t[0]++ {
				if err := ctx.Err(); err != nil {
					return err
				}
				b := Brick{Grid: g}
				for j, k := range t {
					if reverse[j] {
						k = count[j] - 1 - k
					}
					b.Start[j] = k * step[j]
					b.Size[j] = min(step[j], g.Size[j]-b.Start[j])
				}
				b.Origin = g.World(b.Start.Point())
				if err := visit(b); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
