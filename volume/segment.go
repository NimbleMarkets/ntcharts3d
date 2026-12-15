package volume

import (
	"math"
	"slices"
)

// Threshold selects the valid samples from lo to hi, both included.
func (f Field) Threshold(lo, hi float64) (Mask, error) {
	if !finite(lo) || !finite(hi) || hi < lo || f.check(nil) != nil {
		return nil, ErrInvalid
	}
	out := make(Mask, len(f.Values))
	err := f.each(nil, func(i int, x float64) {
		if x >= lo && x <= hi {
			out[i] = 1
		}
	})
	return out, err
}
func (g Grid) adjacent(i int, visit func(int, int)) {
	stride := 1
	for a, n := range g.Size {
		j := (i / stride) % n
		if j > 0 {
			visit(i-stride, a)
		}
		if j+1 < n {
			visit(i+stride, a)
		}
		stride *= n
	}
}

// Grow selects the six-connected threshold component containing seed.
func (f Field) Grow(seed Index, lo, hi float64) (Mask, error) {
	m, err := f.Threshold(lo, hi)
	if err != nil {
		return nil, err
	}
	i := f.Offset(seed)
	if i < 0 || m[i] == 0 {
		return nil, ErrEmpty
	}
	out := make(Mask, len(m))
	f.fill(m, i, nil, func(j int) { out[j] = 1 })
	return out, nil
}
func (g Grid) fill(todo Mask, i int, q []uint32, fn func(int)) []uint32 {
	q = append(q[:0], uint32(i))
	todo[i] = 0
	for head := 0; head < len(q); head++ {
		j := int(q[head])
		fn(j)
		g.adjacent(j, func(k, _ int) {
			if todo[k] != 0 {
				todo[k] = 0
				q = append(q, uint32(k))
			}
		})
	}
	return q
}

// Components labels foreground in first-voxel order, reserving zero for background.
func (g Grid) Components(m Mask) ([]uint32, uint32, error) {
	if len(m) == 0 || len(m) != g.Count() {
		return nil, 0, ErrInvalid
	}
	labels := make([]uint32, len(m))
	var count uint32
	var q []uint32
	todo := slices.Clone(m)
	for i, x := range todo {
		if x != 0 {
			count++
			q = g.fill(todo, i, q, func(j int) { labels[j] = count })
		}
	}
	return labels, count, nil
}

// Brush edits a copy of a binary mask in a physical sphere. A nil mask starts
// empty. Painting selects only valid samples; erasing clears any sample.
func (f Field) Brush(m Mask, center Point, radius float64, erase bool) (Mask, error) {
	if f.check(m) != nil || !finite(radius) || radius <= 0 || radius > 1e12 || f.nearest(center) < 0 {
		return nil, ErrInvalid
	}
	out := make(Mask, len(f.Values))
	copy(out, m)
	p := f.Local(center)
	var lo, hi Index
	for a, x := range p {
		r := radius / f.Spacing[a]
		lo[a] = int(max(0, math.Floor(x-r)))
		hi[a] = int(min(float64(f.Size[a]-1), math.Ceil(x+r)))
	}
	for z := lo[2]; z <= hi[2]; z++ {
		for y := lo[1]; y <= hi[1]; y++ {
			for x := lo[0]; x <= hi[0]; x++ {
				q := Index{x, y, z}
				i := f.Offset(q)
				if !erase && !f.valid(i) {
					continue
				}
				var d float64
				for j, v := range q {
					u := (float64(v) - p[j]) * f.Spacing[j]
					d += u * u
				}
				if d <= radius*radius {
					out[i] = 1
					if erase {
						out[i] = 0
					}
				}
			}
		}
	}
	return out, nil
}

// Smooth applies one spacing-weighted majority pass on a binary mask.
func (f Field) Smooth(m Mask) (Mask, error) {
	if m == nil || f.check(m) != nil {
		return nil, ErrInvalid
	}
	out := make(Mask, len(m))
	scale := min(f.Spacing[0], f.Spacing[1], f.Spacing[2])
	for i := range m {
		if !f.valid(i) {
			continue
		}
		score, total := 0., 0.
		f.adjacent(i, func(j, a int) {
			if f.valid(j) {
				w := scale / f.Spacing[a]
				total += w
				if m[j] != 0 {
					score += w
				} else {
					score -= w
				}
			}
		})
		// A tie is judged against the votes cast: weights across very
		// unequal spacings can all be tiny.
		if tie := total * 1e-12; score > tie || math.Abs(score) <= tie && m[i] != 0 {
			out[i] = 1
		}
	}
	return out, nil
}

// SliceOutline returns a binary mask of foreground cells touching the edge
// or a background neighbour along x or y in the selected z slice.
func (g Grid) SliceOutline(mask Mask, z int) (Mask, error) {
	if n := g.Count(); n == 0 || len(mask) != n || z < 0 || z >= g.Size[2] {
		return nil, ErrInvalid
	}
	w, h := g.Size[0], g.Size[1]
	plane := mask[z*w*h : (z+1)*w*h]
	out := make(Mask, len(plane))
	for i, x := range plane {
		if x != 0 && (i%w == 0 || i%w == w-1 || i < w || i >= len(plane)-w || plane[i-1] == 0 || plane[i+1] == 0 || plane[i-w] == 0 || plane[i+w] == 0) {
			out[i] = 1
		}
	}
	return out, nil
}
