package scene

import (
	"github.com/relaxgameing/computerGraphics/geom"
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/relaxgameing/computerGraphics/texture"
)

type Model struct {
	name      string
	triangles []geom.Triangle
	textures  []texture.Texture
}

func NewModel(name string, t []geom.Triangle, textures []texture.Texture) *Model {
	return &Model{
		name:      name,
		triangles: t,
		textures:  textures,
	}
}

func (m Model) Name() string                   { return m.name }
func (m Model) TriangleCount() int             { return len(m.triangles) }
func (m Model) TriangleAt(i int) geom.Triangle { return m.triangles[i] }
func (m Model) Textures() []texture.Texture    { return m.textures }

func EmptyModel() *Model {
	return &Model{}
}

type ModelInstance struct {
	name           string
	model          *Model
	scale          homocoord.Vec3
	translation    homocoord.Vec3
	rotation       homocoord.Mat4
	boundingSphere geom.Sphere
}

func NewModelInstance(name string, model *Model, scale, translation homocoord.Vec3, rotation homocoord.Mat4, boundingSphere geom.Sphere) ModelInstance {
	return ModelInstance{
		name:           name,
		model:          model,
		scale:          scale,
		translation:    translation,
		rotation:       rotation,
		boundingSphere: boundingSphere,
	}
}

func (mi ModelInstance) Name() string {
	return mi.name
}

func (mi ModelInstance) Model() *Model {
	return mi.model
}

func (mi ModelInstance) GetScale() homocoord.Vec3 {
	return mi.scale
}

func (mi ModelInstance) GetTranslation() homocoord.Vec3 {
	return mi.translation
}

func (mi ModelInstance) GetRotation() homocoord.Mat4 {
	return mi.rotation
}

func (mi ModelInstance) GetBoundingSphere() geom.Sphere {
	return mi.boundingSphere
}
