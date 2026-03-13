package light

import (
	"math"

	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/relaxgameing/computerGraphics/raytracing/scene/entity"
	"github.com/veandco/go-sdl2/sdl"
)

type DirectionalLight struct {
	style     LightType
	direction homocoord.Vec3
	intensity float32
	color     sdl.Color
}

func NewDirectionalLight(direction homocoord.Vec3, intensity float32, color sdl.Color) *DirectionalLight {
	return &DirectionalLight{DIRECTIONAL_LIGHT, direction, intensity, color}
}

func (d *DirectionalLight) GetType() LightType {
	return d.style
}
func (d *DirectionalLight) IsPointInFov(pointToCheck homocoord.Vec3, sceneEntities []entity.Entity) bool {
	return true
}

func (d *DirectionalLight) ComputeDiffuseReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3) float32 {
	dot := normalVectorOfPoint.Dot(d.direction)
	if dot <= 0 {
		return 0
	}

	return d.intensity * (dot /
		(normalVectorOfPoint.Magnitude() * d.direction.Magnitude()))
}

func (d *DirectionalLight) ComputeSpecularReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3, specular float32, cameraPosition homocoord.Vec3) float32 {

	dot := normalVectorOfPoint.Dot(d.direction)

	reflectedVector := normalVectorOfPoint.ScalarPrd(2 * dot).Subtract(d.direction)
	viewVector := cameraPosition.Subtract(point)

	dot = reflectedVector.Dot(viewVector)

	if dot <= 0 {
		return 0
	}

	return float32(math.Pow(float64(dot/(reflectedVector.Magnitude()*viewVector.Magnitude())), float64(specular)))

}
