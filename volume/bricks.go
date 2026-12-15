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

// BricksBackToFront traverses the grid farthest first for parallel rays
// travelling in direction in world space. Each axis is traversed against
// its ray component, including when the final brick is smaller.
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
	for z := 0; z < g.Size[2]; z += step[2] {
		for y := 0; y < g.Size[1]; y += step[1] {
			for x := 0; x < g.Size[0]; x += step[0] {
				if err := ctx.Err(); err != nil {
					return err
				}
				b := Brick{g, Index{x, y, z}}
				for j, v := range b.Start {
					b.Size[j] = min(step[j], g.Size[j]-v)
					if reverse[j] {
						b.Start[j] = g.Size[j] - v - b.Size[j]
					}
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
