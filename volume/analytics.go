package volume

import "math"

// Stats summarizes the valid samples of a selection. Volume is their count
// times the volume of one cell.
type Stats struct {
	Count                          int
	Mean, StdDev, Min, Max, Volume float64
}

// Statistics uses population variance. Volume is in cubed world units.
func (f Field) Statistics(m Mask) (Stats, error) {
	var s tally
	if err := f.each(m, func(_ int, x float64) { s.add(x) }); err != nil {
		return Stats{}, err
	}
	return s.stats(f.Grid)
}

// tally accumulates statistics one sample at a time.
type tally struct {
	Stats
	sum float64
}

func (s *tally) add(x float64) {
	if s.Count == 0 {
		s.Min = x
		s.Max = x
	}
	s.Count++
	s.Min = min(s.Min, x)
	s.Max = max(s.Max, x)
	delta := x - s.Mean
	s.Mean += delta / float64(s.Count)
	s.sum += delta * (x - s.Mean)
}

func (t *tally) stats(f Grid) (Stats, error) {
	s := t.Stats
	if s.Count == 0 {
		return Stats{}, ErrEmpty
	}
	s.StdDev = math.Sqrt(t.sum / float64(s.Count))
	s.Volume = float64(s.Count) * f.Spacing[0] * f.Spacing[1] * f.Spacing[2]
	if !finite(s.StdDev) || !finite(s.Mean) {
		return Stats{}, ErrInvalid
	}
	return s, nil
}

// bin places x, at most width above zero, in one of n equal bins of that
// range. An internal boundary belongs to the bin above it, and width itself
// to the last bin.
func bin(x, width float64, n int) int {
	// Scale before dividing: x/width*n lands just under a whole number for
	// values that sit exactly on a boundary.
	if scaled := x * float64(n); finite(scaled) {
		return min(n-1, int(scaled/width))
	}
	return min(n-1, int(x/width*float64(n)))
}

// Histogram counts valid samples in n equal bins from lo to hi. It includes
// both endpoints and ignores out-of-range samples. An internal boundary
// belongs to the bin above it.
func (f Field) Histogram(m Mask, lo, hi float64, n int) ([]int, error) {
	if n < 1 || n > 65536 || !finite(hi-lo) || hi <= lo {
		return nil, ErrInvalid
	}
	bins := make([]int, n)
	err := f.each(m, func(_ int, x float64) {
		if x >= lo && x <= hi {
			bins[bin(x-lo, hi-lo, n)]++
		}
	})
	return bins, err
}

// Window is a display range given by its middle and its full width.
type Window struct{ Level, Width float64 }

// Range returns the window's lower and upper values. The width must be
// above zero and both ends finite.
func (w Window) Range() ([2]float64, error) {
	l, h := w.Level-w.Width/2, w.Level+w.Width/2
	if !finite(l) || !finite(h) || l >= h {
		return [2]float64{}, ErrInvalid
	}
	return [2]float64{l, h}, nil
}

// MIP projects along axis. Remaining dimensions retain their original order.
// A ray without valid samples has value NaN.
func (f Field) MIP(axis int, m Mask) ([]float64, error) {
	if axis < 0 || axis > 2 || f.check(m) != nil {
		return nil, ErrInvalid
	}
	a, b := 0, 2
	if axis == 0 {
		a = 1
	}
	if axis == 2 {
		b = 1
	}
	out := make([]float64, f.Size[a]*f.Size[b])
	for i := range out {
		out[i] = math.NaN()
	}
	var p Index
	i := 0
	for p[2] = 0; p[2] < f.Size[2]; p[2]++ {
		for p[1] = 0; p[1] < f.Size[1]; p[1]++ {
			for p[0] = 0; p[0] < f.Size[0]; p[0], i = p[0]+1, i+1 {
				if (m != nil && m[i] == 0) || !f.valid(i) {
					continue
				}
				j := p[a] + p[b]*f.Size[a]
				if x := f.Values[i]; math.IsNaN(out[j]) || x > out[j] {
					out[j] = x
				}
			}
		}
	}
	return out, nil
}

// Sample is one interpolated reading. Distance is measured along its
// profile or row. Value is finite when Valid, and zero otherwise.
type Sample struct {
	Distance, Value float64
	Valid           bool
}

// Profile takes n equally spaced trilinear samples, including both endpoints.
// A sample outside the grid or touching invalid data is marked invalid.
func (f Field) Profile(start, end Point, n int) ([]Sample, error) {
	if f.check(nil) != nil || n < 2 || n > 65536 {
		return nil, ErrInvalid
	}
	a, b := f.Local(start), f.Local(end)
	var length float64
	for i := range a {
		length = math.Hypot(length, start[i]-end[i])
	}
	if !finite(length) {
		return nil, ErrInvalid
	}
	out := make([]Sample, n)
	f.profile(a, b, length, out)
	return out, nil
}

// profile interpolates in grid coordinates so repeated plane rows need no
// per-pixel world transform or temporary slice.
func (f Field) profile(a, b Point, length float64, out []Sample) {
	for i := range out {
		t := float64(i) / float64(max(1, len(out)-1))
		out[i] = f.interpolate(a, b, t)
		out[i].Distance = t * length
	}
}

func (f Field) interpolate(a, b Point, t float64) Sample {
	var base Index
	var frac Point
	for j, x := range a {
		// Round the second product before addition to keep profile and
		// section samples consistent where fused operations are available.
		v := (1-t)*x + float64(t*b[j])
		hi := float64(f.Size[j] - 1)
		if !(v >= -1e-8 && v <= hi+1e-8) {
			return Sample{}
		}
		v = min(hi, max(0, v))
		base[j] = int(v)
		frac[j] = v - float64(base[j])
	}
	var val float64
	for k := range 8 {
		p := base
		weight := 1.
		for j, v := range frac {
			if k&(1<<j) != 0 {
				p[j]++
				weight *= v
			} else {
				weight *= 1 - v
			}
		}
		if weight == 0 {
			continue
		}
		idx := f.Offset(p)
		if !f.valid(idx) {
			return Sample{}
		}
		val += weight * f.Values[idx]
	}
	return Sample{Value: val, Valid: finite(val)}
}
