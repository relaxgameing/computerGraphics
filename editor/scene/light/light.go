package light

import (
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
)

const (
	Epsilon float32 = 0.001
)

type LightType int

const (
	POINT_LIGHT LightType = iota
	DIRECTIONAL_LIGHT
	AMBIENT_LIGHT
)

type Light interface {
	GetType() LightType
	ComputeDiffuseReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3) float32
	ComputeSpecularReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3, specular float32, cameraPosition homocoord.Vec3) float32
}
