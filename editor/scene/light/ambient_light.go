package light

import (
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/relaxgameing/computerGraphics/raytracing/scene/entity"
	"github.com/veandco/go-sdl2/sdl"
)

type AmbientLight struct {
	style     LightType
	intensity float32
	color     sdl.Color
}

func NewAmbientLight(intensity float32, color sdl.Color) *AmbientLight {
	return &AmbientLight{AMBIENT_LIGHT, intensity, color}
}

func (a *AmbientLight) GetType() LightType {
	return a.style
}

func (a *AmbientLight) IsPointInFov(pointToCheck homocoord.Vec3, sceneEntities []entity.Entity) bool {
	return true
}

func (a *AmbientLight) ComputeDiffuseReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3) float32 {
	return a.intensity
}

func (a *AmbientLight) ComputeSpecularReflectionIntensityOfPoint(point homocoord.Vec3, normalVectorOfPoint homocoord.Vec3, specular float32, cameraPosition homocoord.Vec3) float32 {
	return 0
}
