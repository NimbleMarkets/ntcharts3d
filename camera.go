// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"math"

	"nimbleterminal.dev/nt3d"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

type Projection = nt3d.Projection

const (
	Orthographic = nt3d.Orthographic
	Perspective  = nt3d.Perspective

	minCameraDistance = .15
	maxCameraDistance = 100
)

// Camera uses degrees for Alpha (elevation) and Beta (azimuth). Distance and
// Target use normalized units: geometry is centered at the origin and its
// longest extent spans two units.
type Camera struct {
	Alpha, Beta, Distance float64
	Target                nt3dmath.Vec3
	Projection            Projection
	AutoRotate            bool
	ResumeAfter           float64 // idle seconds before rotation resumes after input
}

// DefaultCamera returns a Camera initialized with some typical default values.
func DefaultCamera() Camera {
	return Camera{Alpha: 25, Beta: 40, Distance: 3.4, ResumeAfter: 2}
}

func (c Camera) valid() Camera {
	if !nt3dmath.IsFinite(c.Alpha) {
		c.Alpha = 25
	}
	if !nt3dmath.IsFinite(c.Beta) {
		c.Beta = 40
	}
	c.Alpha = math.Max(-89, math.Min(89, c.Alpha))
	c.Beta = math.Mod(c.Beta, 360)
	if !nt3dmath.IsFinite(c.Distance) || c.Distance <= 0 {
		c.Distance = 3.4
	}
	c.Distance = max(minCameraDistance, min(maxCameraDistance, c.Distance))
	if !nt3dmath.IsFinite(float64(c.Target.X)) || !nt3dmath.IsFinite(float64(c.Target.Y)) || !nt3dmath.IsFinite(float64(c.Target.Z)) {
		c.Target = nt3dmath.Vec3{}
	}
	if c.Projection != Perspective {
		c.Projection = Orthographic
	}
	if !nt3dmath.IsFinite(c.ResumeAfter) || c.ResumeAfter <= 0 {
		c.ResumeAfter = 2
	}
	return c
}

// sceneReach is how far normalized geometry lies from the origin at most:
// the corner of the two-unit cube it is fitted to.
const sceneReach = 1.7320508

// eyeDistance is how far the engine's eye sits from the target, and reach how
// far the scene can lie from the target. A perspective eye is at Distance. An
// orthographic view takes only its scale from Distance, so once Distance would
// bring the eye into the scene the eye is held outside it: zooming in then
// never walks a clipping plane through the scene. Further out the eye stays at
// Distance, which keeps those pictures exactly as they were.
func (c Camera) eyeDistance() (eye, reach float64) {
	tx, ty, tz := float64(c.Target.X), float64(c.Target.Y), float64(c.Target.Z)
	reach = math.Sqrt(tx*tx+ty*ty+tz*tz) + sceneReach
	if c.Projection == Orthographic && c.Distance < reach*1.01 {
		return reach * 1.5, reach
	}
	return c.Distance, reach
}

func (c Camera) basis() (eye, right, up, forward nt3dmath.Vec3) {
	c = c.valid()
	d, _ := c.eyeDistance()
	a, b := c.Alpha*math.Pi/180, c.Beta*math.Pi/180
	eye = c.Target.Add(nt3dmath.Vec3{X: float32(d * math.Cos(a) * math.Cos(b)), Y: float32(d * math.Cos(a) * math.Sin(b)), Z: float32(d * math.Sin(a))})
	forward = c.Target.Sub(eye).Normalize()
	right = forward.Cross(nt3dmath.Vec3{Z: 1}).Normalize()
	up = right.Cross(forward)
	return
}

func validAspect(aspect float32) float32 {
	if !validFloat(aspect) || aspect < 1e-4 || aspect > 1e4 {
		return 1
	}
	return aspect
}

func (c Camera) Matrix(aspect float32) nt3dmath.Mat4 {
	aspect = validAspect(aspect)
	return c.engineCamera(aspect).Matrix(aspect)
}

// RayFromCell returns a ray through a cell center, accounting for cell dimensions.
func (c Camera) RayFromCell(x, y, cols, rows, cellW, cellH int) nt3dmath.Ray {
	return c.ray(float32(x)+.5, float32(y)+.5, cols, rows, cellW, cellH)
}

func (c Camera) ray(x, y float32, cols, rows, cw, ch int) nt3dmath.Ray {
	aspect := float32(1)
	if cols >= 1 && rows >= 1 && cw >= 1 && ch >= 1 {
		aspect = float32(cols*cw) / float32(rows*ch)
	}
	return c.engineCamera(aspect).RayFromPixel(x*float32(cw), y*float32(ch), cols*cw, rows*ch)
}

// Map fields explicitly so added engine camera features do not couple the
// chart's public orbit-camera layout to the engine's struct layout. The
// aspect is the viewport's width over its height.
func (c Camera) engineCamera(aspect float32) nt3d.Camera {
	c = c.valid()
	e := nt3d.Camera{
		Elevation: c.Alpha, Azimuth: c.Beta, Distance: c.Distance, Target: c.Target,
		Projection: c.Projection, AutoRotate: c.AutoRotate, ResumeAfter: c.ResumeAfter,
		// Preserve the chart's clipping distances across nt3d versions. Both
		// planes must be explicit to keep the perspective far plane finite.
		Near: c.Distance * (.01 / 3.4), Far: c.Distance * (200 / 3.4),
	}
	if eye, reach := c.eyeDistance(); eye != c.Distance {
		// The engine sizes an orthographic view from its eye's distance, so
		// state the size the chart's distance means, and fit the planes
		// around the scene rather than the eye.
		aspect = validAspect(aspect)
		h := float32(c.Distance * .5)
		e.Distance, e.Xmag, e.Ymag = eye, float64(h*aspect), float64(h)
		e.Near, e.Far = eye-reach*1.4, eye+reach*1.4
	}
	return e
}
