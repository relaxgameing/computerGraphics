package viewfrustum

import (
	"github.com/relaxgameing/computerGraphics/geom"
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
)

type ViewFrustum5 struct {
	planes []*geom.Plane
}

func New5PlaneFrustum() *ViewFrustum5 {
	return &ViewFrustum5{
		planes: []*geom.Plane{
			geom.NewPlane(homocoord.Vec3{X: 0, Y: 0, Z: 1}, 1),
			geom.NewPlane(homocoord.Vec3{X: BySqrt2, Y: 0, Z: BySqrt2}, 0),
			geom.NewPlane(homocoord.Vec3{X: -BySqrt2, Y: 0, Z: BySqrt2}, 0),
			geom.NewPlane(homocoord.Vec3{X: 0, Y: BySqrt2, Z: BySqrt2}, 0),
			geom.NewPlane(homocoord.Vec3{X: 0, Y: -BySqrt2, Z: BySqrt2}, 0),
		},
	}
}

func (view *ViewFrustum5) ObjectInsideFrustum(origin homocoord.Vec3, radius float32) InteractionWithPlane {
	for _, plane := range view.planes {
		dist := plane.DistanceFromPlane(origin)
		if dist < 0 {
			if -dist > radius {
				return OutsideVolume
			} else {
				return PartiallyInside
			}
		}
	}

	return InsideVolume
}

func (view *ViewFrustum5) TriangleInsideFrustum(triangle geom.Triangle) []geom.Triangle {

	for _, plane := range view.planes {
		triangles, ok := view.TriangleInsidePlane(*plane, triangle)
		if !ok {
			return triangles
		}
	}

	return []geom.Triangle{triangle}
}

func (view *ViewFrustum5) TriangleInsidePlane(plane geom.Plane, triangle geom.Triangle) ([]geom.Triangle, bool) {
	inside := make([]geom.Vertex, 0)
	outside := make([]geom.Vertex, 0)
	for i := 0; i < 2; i++ {
		vertex := triangle.GetVertex(i)
		if plane.DistanceFromPlane(vertex.Vec3) > 0 {
			inside = append(inside, vertex)
		} else {
			outside = append(outside, vertex)
		}
	}

	switch len(inside) {
	case 0:
		return []geom.Triangle{}, false
	case 1:
		iPoint := inside[0]
		edgePoint1, _ := plane.IntersectsLine(iPoint.Vec3, outside[0].Vec3)
		edgePoint2, _ := plane.IntersectsLine(iPoint.Vec3, outside[1].Vec3)

		temp := edgePoint1.Magnitude() / (inside[0].Subtract(outside[0].Vec3).Magnitude())
		v1 := geom.NewVertex(
			*geom.NewPointFromVec3(edgePoint1),
			geom.VertexWithUV(geom.LerpOnVec2(inside[0].UV(), outside[0].UV(), temp)),
		)

		temp = edgePoint2.Magnitude() / (inside[0].Subtract(outside[1].Vec3).Magnitude())
		v2 := geom.NewVertex(
			*geom.NewPointFromVec3(edgePoint2),
			geom.VertexWithUV(geom.LerpOnVec2(inside[0].UV(), outside[1].UV(), temp)),
		)
		return []geom.Triangle{
			*geom.NewTriangle(iPoint, *v1, *v2, triangle.GetColor()),
		}, false

	case 2:
		iPoint1 := inside[0]
		iPoint2 := inside[1]
		outside := outside[0]

		x, _ := plane.IntersectsLine(iPoint1.Vec3, outside.Vec3)
		y, _ := plane.IntersectsLine(iPoint2.Vec3, outside.Vec3)
		temp := x.Magnitude() / (iPoint1.Subtract(outside.Vec3).Magnitude())
		v1 := geom.NewVertex(
			*geom.NewPointFromVec3(x),
			geom.VertexWithUV(geom.LerpOnVec2(inside[0].UV(), outside.UV(), temp)),
		)

		temp = y.Magnitude() / (iPoint2.Subtract(outside.Vec3).Magnitude())
		v2 := geom.NewVertex(
			*geom.NewPointFromVec3(y),
			geom.VertexWithUV(geom.LerpOnVec2(iPoint2.UV(), outside.UV(), temp)),
		)
		return []geom.Triangle{
			*geom.NewTriangle(iPoint1, *v1, iPoint2, triangle.GetColor()),
			*geom.NewTriangle(*v1, *v2, iPoint2, triangle.GetColor()),
		}, false
	default:
		return []geom.Triangle{triangle}, true
	}
}
