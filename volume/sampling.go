package volume

import (
	"math"
	"slices"
)

// Interpolation selects how a world position is read from a field.
type Interpolation uint8

const (
	Trilinear Interpolation = iota
	Nearest
)

func validPoint(p Point) bool { return finite(p[0]) && finite(p[1]) && finite(p[2]) }

// SampleAt reads a world point. Valid is false outside the field or when
// any contributing sample is missing. Nearest includes the outer half cells.
func (f Field) SampleAt(p Point, mode Interpolation) (Sample, error) {
	if f.check(nil) != nil || mode > Nearest || !validPoint(p) {
		return Sample{}, ErrInvalid
	}
	return f.sampleAt(p, mode), nil
}
func (f Field) sampleAt(p Point, mode Interpolation) Sample {
	if mode == Nearest {
		i := f.nearest(p)
		if i < 0 || !f.valid(i) {
			return Sample{}
		}
		return Sample{Value: f.Values[i], Valid: true}
	}
	local := f.Local(p)
	return f.interpolate(local, local, 0)
}

// SamplePoints preserves input order, including invalid samples.
func (f Field) SamplePoints(points []Point, mode Interpolation) ([]Sample, error) {
	if f.check(nil) != nil || mode > Nearest || len(points) == 0 || len(points) > MaxSamples {
		return nil, ErrInvalid
	}
	out := make([]Sample, len(points))
	for i, p := range points {
		if !validPoint(p) {
			return nil, ErrInvalid
		}
		out[i] = f.sampleAt(p, mode)
	}
	return out, nil
}

// Patch copies an odd-sized region around the nearest voxel to center.
// The returned field preserves world coordinates. The start index in the
// original grid can be negative. Out-of-bounds cells have Valid set to zero.
func (f Field) Patch(center Point, size Index) (Field, Index, error) {
	g := f.Grid
	g.Size = size
	count := g.Count()
	if f.check(nil) != nil || count == 0 {
		return Field{}, Index{}, ErrInvalid
	}
	i := f.nearest(center)
	if i < 0 {
		return Field{}, Index{}, ErrInvalid
	}
	start := f.AtIndex(i)
	for k, n := range size {
		if n%2 == 0 {
			return Field{}, Index{}, ErrInvalid
		}
		start[k] -= n / 2
	}
	g.Origin = f.World(start.Point())
	if !validPoint(g.Origin) {
		return Field{}, Index{}, ErrInvalid
	}
	out := Field{Grid: g, Values: make([]float64, count), Valid: make(Mask, count)}
	for j := range count {
		q := g.AtIndex(j)
		for k := range q {
			q[k] += start[k]
		}
		if src := f.Offset(q); src >= 0 && f.valid(src) {
			out.Values[j] = f.Values[src]
			out.Valid[j] = 1
		}
	}
	return out, start, nil
}

// BoxStatistics includes voxel centres on either boundary. Size gives the
// full side lengths along world axes. No full-volume mask is allocated, and
// only the samples the box can reach are visited.
func (f Field) BoxStatistics(center, size Point) (Stats, error) {
	if !validPoint(center) || !validPoint(size) || min(size[0], size[1], size[2]) <= 0 || f.check(nil) != nil {
		return Stats{}, ErrInvalid
	}
	half := Point{size[0] / 2, size[1] / 2, size[2] / 2}
	var s tally
	if lo, hi, ok := f.reach(center, half); ok {
		f.eachIn(lo, hi, func(p Index, x float64) {
			q := f.World(p.Point())
			for k, v := range q {
				if math.Abs(v-center[k]) > half[k] {
					return
				}
			}
			s.add(x)
		})
	}
	return s.stats(f.Grid)
}

// Gradient estimates each world-axis derivative by centred differences.
// An axis with a missing neighbour is invalid, as is the resulting magnitude.
func (f Field) Gradient(center Point, step float64) ([3]Sample, Sample, error) {
	var g [3]Sample
	if f.check(nil) != nil || !validPoint(center) || !finite(step) || step <= 0 {
		return g, Sample{}, ErrInvalid
	}
	mag := Sample{Valid: true}
	for k := range center {
		a, b := center, center
		a[k] -= step
		b[k] += step
		if a[k] == b[k] || !finite(a[k]) || !finite(b[k]) {
			return [3]Sample{}, Sample{}, ErrInvalid
		}
		lo, hi := f.sampleAt(a, Trilinear), f.sampleAt(b, Trilinear)
		if !lo.Valid || !hi.Valid {
			mag.Valid = false
			continue
		}
		d := (hi.Value - lo.Value) / (2 * step)
		if !finite(d) {
			return [3]Sample{}, Sample{}, ErrInvalid
		}
		g[k] = Sample{Value: d, Valid: true}
		mag.Value = math.Hypot(mag.Value, d)
	}
	// Finite derivatives can still have a magnitude that is not.
	if !finite(mag.Value) {
		return [3]Sample{}, Sample{}, ErrInvalid
	}
	if !mag.Valid {
		mag.Value = 0
	}
	return g, mag, nil
}

// Bin reports an aggregate over Count valid samples. Zero count is missing.
type Bin struct {
	Value float64
	Count int
}

func (b *Bin) mean(x float64) {
	b.Count++
	n := float64(b.Count)
	if delta := x - b.Value; finite(delta) {
		b.Value += delta / n
	} else {
		// Opposite signs can overflow the difference even for a finite mean.
		b.Value = b.Value*((n-1)/n) + x/n
	}
}

// RadialProfile averages voxel centres in equally wide spherical shells.
// Internal boundaries belong to the outer bin, and radius is inclusive.
// Only the samples the sphere can reach are visited.
func (f Field) RadialProfile(center Point, radius float64, n int) ([]Bin, error) {
	if !validPoint(center) || !finite(radius) || radius <= 0 || n < 1 || n > 65536 || f.check(nil) != nil {
		return nil, ErrInvalid
	}
	out := make([]Bin, n)
	if lo, hi, ok := f.reach(center, Point{radius, radius, radius}); ok {
		f.eachIn(lo, hi, func(p Index, x float64) {
			q := sub(f.World(p.Point()), center)
			d := math.Hypot(q[0], math.Hypot(q[1], q[2]))
			if d <= radius {
				out[bin(d, radius, n)].mean(x)
			}
		})
	}
	return out, nil
}

// Percentiles interpolates ranks p/100*(count-1) for each requested
// percentage. It sorts a private copy of the selected values.
func (f Field) Percentiles(mask Mask, percentages []float64) ([]float64, int, error) {
	if len(percentages) == 0 || len(percentages) > 65536 || f.check(mask) != nil {
		return nil, 0, ErrInvalid
	}
	for _, p := range percentages {
		if !(p >= 0 && p <= 100) {
			return nil, 0, ErrInvalid
		}
	}
	capacity := len(f.Values)
	if mask != nil {
		capacity = 0
		for _, x := range mask {
			if x != 0 {
				capacity++
			}
		}
	}
	values := make([]float64, 0, capacity)
	if err := f.each(mask, func(_ int, x float64) { values = append(values, x) }); err != nil {
		return nil, 0, err
	}
	if len(values) == 0 {
		return nil, 0, ErrEmpty
	}
	slices.Sort(values)
	out := make([]float64, len(percentages))
	for i, p := range percentages {
		pos := p / 100 * float64(len(values)-1)
		j := int(pos)
		out[i] = values[j]
		// Weigh the two ranks apart: their difference can overflow.
		if t := pos - float64(j); t > 0 {
			out[i] = (1-t)*values[j] + t*values[min(j+1, len(values)-1)]
		}
	}
	return out, len(values), nil
}
