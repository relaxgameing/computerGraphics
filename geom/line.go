package geom

import (
	"math"

	"github.com/relaxgameing/computerGraphics/common"
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/veandco/go-sdl2/sdl"
)

type LineOptions func(l *Line)

type Line struct {
	//* NOTE: start and end are just name there is no ordering
	start Vertex
	end   Vertex

	intercept float32
	slope     float32

	color sdl.Color
}

func NewLine(p1, p2 Vertex, options ...LineOptions) *Line {
	// slope := CalculateSlope(p1, p2)
	line := &Line{
		start: p1,
		end:   p2,
		// slope:     slope,
		// intercept: CalculateIntercept(p1, slope),
		color: common.ColorWhite,
	}
	for _, op := range options {
		op(line)
	}

	return line
}

// * Line options
func WithColor(color sdl.Color) LineOptions {
	return func(l *Line) {
		l.color = color
	}
}

// * Line helper functions
func CalculateSlope(p1, p2 Point) float32 {
	return float32(p1.Y-p2.Y) / float32(p1.X-p2.X)
}

func CalculateIntercept(p1 Point, slope float32) float32 {
	return float32(p1.Y) - slope*float32(p1.X)
}

// * Line functions
func (l *Line) GetSlope() float32 {
	return l.slope
}

func (l *Line) GetIntercept() float32 {
	return l.intercept
}

func (l *Line) GetPoints() []Point {
	return []Point{l.start.Point, l.end.Point}
}

func (l *Line) ComputeXForY(y int) float32 {
	return (float32(y) - l.intercept) / l.slope
}

func (l *Line) ComputeYForX(x int) float32 {
	return (float32(x)*l.slope + l.intercept)
}

// * shape Interface
func (l *Line) Draw() []*Vertex {
	points := make([]*Vertex, 0)

	start, end := l.start, l.end
	width := Abs(end.Subtract(start.Vec3).Magnitude())

	invZ1 := 1.0 / start.Z
	invZ2 := 1.0 / end.Z

	uOverZ1 := start.uv.X * invZ1
	uOverZ2 := end.uv.X * invZ2

	vOverZ1 := start.uv.Y * invZ1
	vOverZ2 := end.uv.Y * invZ2

	for i := 0; i <= int(math.Ceil(float64(width))); i++ {
		t := float32(i) / width

		// interpolate inverse Z
		invZ := Lerp(invZ1, invZ2, t)
		Z := 1.0 / invZ

		// perspective correct UV
		uOverZ := Lerp(uOverZ1, uOverZ2, t)
		vOverZ := Lerp(vOverZ1, vOverZ2, t)

		U := uOverZ * Z
		V := vOverZ * Z

		// screen space position
		x := Lerp(start.X, end.X, t)
		y := Lerp(start.Y, end.Y, t)

		intensity := Lerp(start.Intensity, end.Intensity, t)

		points = append(points, NewVertex(
			*NewPoint(x, y, Z, PointWithIntensity(intensity)),
			VertexWithUV(homocoord.Vec2{X: U, Y: V}),
		))
	}

	return points
}

func (l *Line) GetColor() sdl.Color {
	return l.color
}
