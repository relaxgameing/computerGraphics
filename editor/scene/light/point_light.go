package light

import (
	"math"

	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/relaxgameing/computerGraphics/raytracing/scene/entity"
	"github.com/veandco/go-sdl2/sdl"
)

type PointLight struct {
	style     LightType
	source    homocoord.Vec3
	intensity float32
	color     sdl.Color
}

func NewPointLight(source homocoord.Vec3, intensity float32, color sdl.Color) *PointLight {
	return &PointLight{POINT_LIGHT, source, intensity, color}
}

func (p *PointLight) GetType() LightType {
	return p.style
}

func (p *PointLight) IsPointInFov(pointToCheck homocoord.Vec3, sceneEntities []entity.Entity) bool {
	return true
}

func (p *PointLight) ComputeDiffuseReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3) float32 {
	lightVector := p.source.Subtract(point)
	dot := normalVectorOfPoint.Dot(lightVector)
	if dot <= 0 {
		return 0
	}

	return p.intensity * (dot /
		(normalVectorOfPoint.Magnitude() * lightVector.Magnitude()))
}

func (p *PointLight) ComputeSpecularReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3, specular float32, cameraPosition homocoord.Vec3) float32 {

	lightVector := p.source.Subtract(point)
	dot := lightVector.Dot(normalVectorOfPoint)

	reflectedVector := normalVectorOfPoint.ScalarPrd(2 * dot).Subtract(lightVector)
	viewVector := cameraPosition.Subtract(point)

	dot = reflectedVector.Dot(viewVector)

	if dot <= 0 {
		return 0
	}

	return float32(math.Pow(float64(dot/(reflectedVector.Magnitude()*viewVector.Magnitude())), float64(specular)))

}
