package geom

import homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"

type Vertex struct {
	Point
	uv     homocoord.Vec2
	normal homocoord.Vec3
}

type VertexOptions func(*Vertex)

func NewVertex(point Point, opt ...VertexOptions) *Vertex {
	vertex := &Vertex{}

	for _, op := range opt {
		op(vertex)
	}
	vertex.Point = point

	return vertex
}

func VertexWithUV(uv homocoord.Vec2) VertexOptions {
	return func(v *Vertex) {
		v.uv = uv
	}
}

func VertexWithNormal(normal homocoord.Vec3) VertexOptions {
	return func(v *Vertex) {
		v.normal = normal
	}
}

func (v Vertex) UV() homocoord.Vec2 {
	return v.uv
}

func (v Vertex) Normal() homocoord.Vec3 {
	return v.normal
}

func UpperVertex(p1, p2 Vertex) (upper, lower Vertex) {
	if p1.Y >= p2.Y {
		return p1, p2
	}
	return p2, p1
}
