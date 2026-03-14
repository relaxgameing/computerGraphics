package homocoord

import "math"

type Vec4 struct {
	X, Y, Z, W float32
}

// Vec4 methods
func (v Vec4) Add(p Vec4) Vec4 {
	return Vec4{X: v.X + p.X, Y: v.Y + p.Y, Z: v.Z + p.Z, W: v.W + p.W}
}

func (v Vec4) Dot(p Vec4) float32 {
	return v.X*p.X + v.Y*p.Y + v.Z*p.Z + v.W*p.W
}

func (v Vec4) Magnitude() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z + v.W*v.W)))
}

func (v Vec4) ScalarPrd(factor float32) Vec4 {
	return Vec4{X: v.X * factor, Y: v.Y * factor, Z: v.Z * factor, W: v.W * factor}
}

func (v Vec4) Subtract(p Vec4) Vec4 {
	return Vec4{X: v.X - p.X, Y: v.Y - p.Y, Z: v.Z - p.Z, W: v.W - p.W}
}

func (v Vec4) UnitVector() Vec4 {
	mag := v.Magnitude()
	if mag == 0 {
		return Vec4{} // or panic("zero magnitude")
	}
	return v.ScalarPrd(1 / mag)
}
