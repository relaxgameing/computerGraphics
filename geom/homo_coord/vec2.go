package homocoord

import "math"

type Vec2 struct {
	X, Y float32
}

func (v Vec2) Add(p Vec2) Vec2 {
	return Vec2{X: v.X + p.X, Y: v.Y + p.Y}
}

func (v Vec2) Dot(p Vec2) float32 {
	return v.X*p.X + v.Y*p.Y
}

func (v Vec2) Magnitude() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y)))
}

func (v Vec2) ScalarPrd(factor float32) Vec2 {
	return Vec2{X: v.X * factor, Y: v.Y * factor}
}

func (v Vec2) Subtract(p Vec2) Vec2 {
	return Vec2{X: v.X - p.X, Y: v.Y - p.Y}
}

func (v Vec2) UnitVector() Vec2 {
	mag := v.Magnitude()
	if mag == 0 {
		return Vec2{} // or panic("zero magnitude")
	}
	return v.ScalarPrd(1 / mag)
}
