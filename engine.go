// ntcharts3d - Copyright (c) 2026 Neomantra Corp.
package ntcharts3d

import (
	"image/color"
	"slices"

	"nimbleterminal.dev/nt3d"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

// engineGeometry borrows immutable chart buffers. Labels and color domains stay
// in the chart layer; they are not rendering concerns.
func engineGeometry(g Geometry) nt3d.Geometry {
	if g.volume != nil {
		return g.volume.draw(nt3dmath.AABB{}).Geometry
	}
	out := nt3d.Geometry{Points: g.Points, Vertices: g.Vertices, Indices: g.Indices,
		Boxes: g.Boxes, Lines: g.Lines, LineWidth: g.LineWidth, Arrows: g.Arrows,
		UV: g.UV, Bounds: g.Bounds}
	if g.Material != nil {
		out.Material = &nt3d.Material{Texture: g.Material.Texture}
		if g.Material.Unlit {
			out.Material.Shading = nt3d.ShadeUnlit
		}
	}
	return out
}

// Render and pick rays need the same eye and forward vector for facing sections.
func engineView(f Frame) nt3d.Frame {
	if f.plot != (nt3dmath.Mat4{}) {
		return nt3d.Frame{Width: f.Width, Height: f.Height, Matrix: f.view, Eye: f.eye, Forward: f.forward, Perspective: f.Perspective}
	}
	return nt3d.Frame{Width: f.Width, Height: f.Height, Matrix: f.Matrix, Eye: f.Eye, Forward: f.Forward, Perspective: f.Perspective}
}

// NT3D derives perspective ray angles from the camera matrix. For volume
// charts put plot normalization on every draw so the lens stays independent
// of data units. Grid lines are already in frame space as far as NT3D is concerned.
func engineFrame(f Frame) nt3d.Frame {
	out := engineView(f)
	out.Revision, out.TextureRevision = f.Revision, f.TextureRevision
	out.Background, out.Lighting = f.Background, engineLighting(f.Light)
	out.Complete, out.DynamicLines = f.complete, f.GridLines
	if f.plot != (nt3dmath.Mat4{}) {
		out.DynamicLines = slices.Clone(f.GridLines)
		for i, v := range out.DynamicLines {
			out.DynamicLines[i].Position = f.plot.Point(v.Position)
		}
	}
	out.Anisotropy = textureAnisotropy(f.Anisotropy)
	out.Draws = make([]nt3d.Draw, len(f.Geometry))
	for i, g := range f.Geometry {
		if g.volume != nil {
			out.Draws[i] = g.volume.frameDraw(f)
		} else {
			if f.plot != (nt3dmath.Mat4{}) && g.localVertices != nil {
				// NT3D applies the inverse transpose of World to normals.
				g.Vertices = g.localVertices
			}
			out.Draws[i] = nt3d.Draw{Geometry: engineGeometry(g), World: f.plot}
		}
	}
	for _, r := range frameOverlayRects(f) {
		out.Overlays = append(out.Overlays, nt3d.OverlayRect{X: r.x, Y: r.y, Width: r.w, Height: r.h, Color: r.c})
	}
	return out
}

// engineLighting preserves the chart's ambient + (1-ambient)*diffuse model.
// An intensity of zero means one in nt3d, so omit lights at the endpoints.
func engineLighting(l Light) nt3d.Lighting {
	var out nt3d.Lighting
	white := color.RGBA{255, 255, 255, 255}
	ambient := max(float32(0), min(float32(1), l.Ambient))
	if ambient > 0 {
		out.Ambient = nt3d.Ambient{Sky: white, Ground: white, Intensity: ambient}
	}
	// A zero direction contributed no diffuse light in the chart API.
	if ambient < 1 && l.Direction != (nt3dmath.Vec3{}) {
		out.Lights = []nt3d.Light{{Kind: nt3d.DirectionalLight, Direction: l.Direction, Color: white, Intensity: 1 - ambient}}
	}
	return out
}
