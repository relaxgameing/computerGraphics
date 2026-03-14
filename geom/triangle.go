package geom

import (
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/veandco/go-sdl2/sdl"
)

type Triangle struct {
	a Vertex
	b Vertex
	c Vertex

	color sdl.Color
}

func NewTriangle(a, b, c Vertex, color sdl.Color) *Triangle {
	triangle := &Triangle{a, b, c, color}

	return triangle
}

func (t *Triangle) GetVertex(i int) Vertex {
	switch i % 3 {
	case 0:
		return t.a
	case 1:
		return t.b
	case 2:
		return t.c
	default:
		return t.a
	}
}

func (t *Triangle) GetColor() sdl.Color {
	return t.color
}

func (t *Triangle) SetVertexIntensity(i int, intensity float32) {
	switch i % 3 {
	case 0:
		t.a.Intensity += intensity
	case 1:
		t.b.Intensity += intensity
	case 2:
		t.c.Intensity += intensity
	default:
	}
}

func (t *Triangle) GetTriangleNormal() homocoord.Vec3 {
	ab := t.b.Subtract(t.a.Vec3)
	ac := t.c.Subtract(t.a.Vec3)

	normal := ab.Cross(ac).UnitVector()

	return normal
}

// * Assumption: Input Points are already Projected
func (t *Triangle) FillTriangle(a, b, c Vertex) []*Point {
	points := make([]*Point, 0)

	x, y := UpperPoint(a.Point, b.Point)
	top, z := UpperPoint(x, c.Point)
	mid, bottom := UpperPoint(y, z)

	longSideXPoints := InterpolateAlongLine(bottom.Y, bottom.X, top.Y, top.X)
	longSideIntensity := InterpolateAlongLine(bottom.Y, bottom.Intensity, top.Y, top.Intensity)
	longSideZPoints := InterpolateAlongLine(bottom.Y, bottom.Z, top.Y, top.Z)

	topMidXPoints := InterpolateAlongLine(mid.Y, mid.X, top.Y, top.X)
	topMidIntensity := InterpolateAlongLine(mid.Y, mid.Intensity, top.Y, top.Intensity)
	topMidZPoints := InterpolateAlongLine(mid.Y, mid.Z, top.Y, top.Z)

	midBottomXPoints := InterpolateAlongLine(bottom.Y, bottom.X, mid.Y, mid.X)
	midBottomIntensity := InterpolateAlongLine(bottom.Y, bottom.Intensity, mid.Y, mid.Intensity)
	midBottomZPoints := InterpolateAlongLine(bottom.Y, bottom.Z, mid.Y, mid.Z)

	otherSideXPoints := append(midBottomXPoints, topMidXPoints...)
	otherSideZPoints := append(midBottomZPoints, topMidZPoints...)
	otherSideIntensity := append(midBottomIntensity, topMidIntensity...)

	idx := 0
	for i := bottom.Y; i <= top.Y; i++ {
		points = append(points, NewLine(
			*NewPoint(longSideXPoints[idx], i, longSideZPoints[idx], PointWithIntensity(longSideIntensity[idx])),
			*NewPoint(otherSideXPoints[idx], i, otherSideZPoints[idx], PointWithIntensity(otherSideIntensity[idx])),
		).Draw()...)
		idx++
	}

	return points
}
