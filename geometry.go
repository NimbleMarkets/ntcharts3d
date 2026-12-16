// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"fmt"

	"nimbleterminal.dev/nt3d"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

type Point = nt3d.Point
type Vertex = nt3d.Vertex
type Box = nt3d.Box

// volumeLayer isolates the experimental volume API from the published nt3d dependency.
type volumeLayer interface {
	count() int64
	draw(nt3dmath.AABB) nt3d.Draw
	frameDraw(Frame) nt3d.Draw
	pick(Frame, float32, float32) (VoxelHit, nt3dmath.Vec3, float32, bool)
}

// Geometry contains points, indexed triangles, boxes, lines and arrows, or a volume.
// Custom Series must not mutate geometry after returning it to the model.
type Geometry struct {
	UV            []UV      // One per vertex when textured.
	Material      *Material // Applies to indexed triangles only.
	Points        []Point
	Vertices      []Vertex
	Indices       []uint32
	Boxes         []Box
	Lines         []Vertex
	LineWidth     float32 // Render pixels for Lines; zero defaults to 1.
	Arrows        []Arrow
	Labels        []string
	Bounds        nt3dmath.AABB
	ColorMin      float32
	ColorMax      float32
	HasColorRange bool
	volume        volumeLayer
	localVertices []Vertex // Before plot aspect correction, for transformed draws.
}

func validateGeometry(g Geometry) error {
	if g.HasColorRange && (!validFloat(g.ColorMin, g.ColorMax) || g.ColorMax < g.ColorMin) {
		return fmt.Errorf("ntcharts3d: invalid color range")
	}
	return engineGeometry(g).Validate()
}
