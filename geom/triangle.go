package geom

import (
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/relaxgameing/computerGraphics/texture"
	"github.com/veandco/go-sdl2/sdl"
)

type Triangle struct {
	a Vertex
	b Vertex
	c Vertex

	color   sdl.Color
	texture *texture.Texture
}

type TriangleOptions func(*Triangle) TriangleOptions

func NewTriangle(a, b, c Vertex, color sdl.Color, opt ...TriangleOptions) *Triangle {
	triangle := &Triangle{a, b, c, color, nil}

	for _, op := range opt {
		op(triangle)
	}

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
func (t *Triangle) FillTriangle(a, b, c Vertex, texture texture.Texture) []*Vertex {
	points := make([]*Vertex, 0)

	x, y := UpperVertex(a, b)
	top, z := UpperVertex(x, c)
	mid, bottom := UpperVertex(y, z)

	longSideXPoints := InterpolateAlongLine(bottom.Y, bottom.X, top.Y, top.X)
	longSideIntensity := InterpolateAlongLine(bottom.Y, bottom.Intensity, top.Y, top.Intensity)
	longSideZPoints := InterpolateAlongLine(bottom.Y, 1/bottom.Z, top.Y, 1/top.Z)
	longSideUPoints := InterpolateAlongLine(bottom.Y, bottom.uv.X/bottom.Z, top.Y, top.uv.X/top.Z)
	longSideVPoints := InterpolateAlongLine(bottom.Y, bottom.uv.Y/bottom.Z, top.Y, top.uv.Y/top.Z)

	topMidXPoints := InterpolateAlongLine(mid.Y, mid.X, top.Y, top.X)
	topMidIntensity := InterpolateAlongLine(mid.Y, mid.Intensity, top.Y, top.Intensity)
	topMidUPoints := InterpolateAlongLine(mid.Y, mid.uv.X/mid.Z, top.Y, top.uv.X/top.Z)
	topMidVPoints := InterpolateAlongLine(mid.Y, mid.uv.Y/mid.Z, top.Y, top.uv.Y/top.Z)
	topMidZPoints := InterpolateAlongLine(mid.Y, 1/mid.Z, top.Y, 1/top.Z)

	midBottomXPoints := InterpolateAlongLine(bottom.Y, bottom.X, mid.Y, mid.X)
	midBottomIntensity := InterpolateAlongLine(bottom.Y, bottom.Intensity, mid.Y, mid.Intensity)
	midBottomUPoints := InterpolateAlongLine(bottom.Y, bottom.uv.X/bottom.Z, mid.Y, mid.uv.X/mid.Z)
	midBottomVPoints := InterpolateAlongLine(bottom.Y, bottom.uv.Y/bottom.Z, mid.Y, mid.uv.Y/mid.Z)
	midBottomZPoints := InterpolateAlongLine(bottom.Y, 1/bottom.Z, mid.Y, 1/mid.Z)

	otherSideXPoints := append(midBottomXPoints, topMidXPoints...)
	otherSideZPoints := append(midBottomZPoints, topMidZPoints...)
	otherSideIntensity := append(midBottomIntensity, topMidIntensity...)
	otherSideUPoints := append(midBottomUPoints, topMidUPoints...)
	otherSideVPoints := append(midBottomVPoints, topMidVPoints...)

	idx := 0
	for i := bottom.Y; i <= top.Y; i++ {
		zi := 1 / longSideZPoints[idx]
		p1 := *NewVertex(*NewPoint(longSideXPoints[idx], i, zi, PointWithIntensity(longSideIntensity[idx])),
			VertexWithUV(homocoord.Vec2{
				X: longSideUPoints[idx] * zi,
				Y: longSideVPoints[idx] * zi,
			}))
		zi = 1 / otherSideZPoints[idx]
		p2 := *NewVertex(
			*NewPoint(otherSideXPoints[idx], i, zi,
				PointWithIntensity(otherSideIntensity[idx]),
			),
			VertexWithUV(
				homocoord.Vec2{
					X: otherSideUPoints[idx] * zi, Y: otherSideVPoints[idx] * zi,
				}),
		)

		points = append(points, NewLine(
			p1, p2,
		).Draw()...)
		idx++
	}

	return points
}
