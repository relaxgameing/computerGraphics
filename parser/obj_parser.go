package parser

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/relaxgameing/computerGraphics/common"
	"github.com/relaxgameing/computerGraphics/editor/scene"
	"github.com/relaxgameing/computerGraphics/geom"
	homocoord "github.com/relaxgameing/computerGraphics/geom/homo_coord"
	"github.com/relaxgameing/computerGraphics/texture"
	"github.com/veandco/go-sdl2/sdl"
)

type ObjParser struct {
	reader   io.Reader
	curColor sdl.Color
}

func NewObjParser() *ObjParser {
	return &ObjParser{}
}

func (obj *ObjParser) ChangeReader(reader io.Reader) {
	obj.reader = reader
}

func (obj *ObjParser) ReadModel() *scene.Model {
	if obj.reader == nil {
		log.Error("ObjParser -> ReadModel", "err", errors.New("Reader is nil"))
		return nil
	}

	name := ""
	vertices := make([]homocoord.Vec3, 0)
	triangles := make([]geom.Triangle, 0)
	uv := make([]homocoord.Vec2, 0)
	normal := make([]homocoord.Vec3, 0)
	textures := make([]texture.Texture, 0)

	reader := bufio.NewReader(obj.reader)
	for {
		line, _, err := reader.ReadLine()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Error("ObjParser -> ReadModel", "err", err)
			return nil
		}

		cmd := string(line)

		switch {
		case strings.HasPrefix(cmd, "usemtl"):
			textures = append(textures, loadTexture(strings.Fields(cmd)[1]))
		case strings.HasPrefix(cmd, "useColor"):
			obj.curColor = common.StringToSdlColor(strings.Fields(cmd)[1])
		case strings.HasPrefix(cmd, "name"):
			name = strings.Fields(cmd)[1]
		case strings.HasPrefix(cmd, "v "):
			vertices = append(vertices, (obj.parseVertex(cmd)))
		case strings.HasPrefix(cmd, "vn "):
			normal = append(normal, (obj.parseVertex(cmd)))
		case strings.HasPrefix(cmd, "vt "):
			uv = append(uv, (obj.parseUV(cmd)))
		case strings.HasPrefix(cmd, "f "):
			tri, err := (obj.parseFace(vertices, uv, normal, cmd))
			if err != nil {
				log.Error("ObjParser -> ReadModel -> parseFace", "err", err)
			}
			triangles = append(triangles, tri)
		}

	}

	return scene.NewModel(name, triangles, textures)
}

func loadTexture(textureName string) texture.Texture {
	return *texture.NewTexture(fmt.Sprintf("scene/texture/%s.jpeg", textureName))
}

func (obj *ObjParser) parseUV(cmd string) homocoord.Vec2 {
	args := strings.Fields(cmd)
	u, _ := strconv.ParseFloat(args[1], 32)
	v, _ := strconv.ParseFloat(args[2], 32)

	return homocoord.Vec2{X: float32(u), Y: float32(v)}
}

// v x y z [w]
func (obj *ObjParser) parseVertex(vertexLine string) homocoord.Vec3 {
	args := strings.Fields(vertexLine)
	x, _ := strconv.ParseFloat(args[1], 32)
	y, _ := strconv.ParseFloat(args[2], 32)
	z, _ := strconv.ParseFloat(args[3], 32)
	return homocoord.Vec3{
		X: float32(x), Y: float32(y), Z: float32(z),
	}
}

// f 1 2 3 				   # Triangle (3 verts)
// f 1/1/1 2/2/2 3/3/3        # Triangle with UVs/normals (right now only this works)
// f 1//1 2//2 3//3           # Triangle with normals only
// f 1/1 2/2 3/3 4/4          # Quad with UVs
func (obj *ObjParser) parseFace(vertices []homocoord.Vec3, uv []homocoord.Vec2,
	normal []homocoord.Vec3, faceLine string) (geom.Triangle, error) {
	args := strings.Fields(faceLine)

	x := strings.Split(args[1], "/")
	y := strings.Split(args[2], "/")
	z := strings.Split(args[3], "/")

	xv, _ := strconv.Atoi(x[0])
	yv, _ := strconv.Atoi(y[0])
	zv, _ := strconv.Atoi(z[0])

	xvt, _ := strconv.Atoi(x[1])
	yvt, _ := strconv.Atoi(y[1])
	zvt, _ := strconv.Atoi(z[1])
	xvt--
	yvt--
	zvt--

	xn, _ := strconv.Atoi(x[2])
	yn, _ := strconv.Atoi(y[2])
	zn, _ := strconv.Atoi(z[2])

	if len(vertices) < max(xv, yv, zv) && min(xv, yv, zv) < 1 {
		return geom.Triangle{}, errors.New("Vertex doesn't exists")
	}

	options := make([]geom.VertexOptions, 0)
	if 0 <= xn && xn < len(normal) {
		options = append(options, geom.VertexWithNormal(normal[xn]))
	}
	if 0 <= xvt && xvt < len(uv) {
		options = append(options, geom.VertexWithUV(uv[xvt]))
	}
	v1 := *geom.NewVertex(*geom.NewPoint(vertices[xv-1].X, vertices[xv-1].Y, vertices[xv-1].Z), options...)
	options = slices.Delete(options, 0, len(options))

	if 0 <= yn && yn < len(normal) {
		options = append(options, geom.VertexWithNormal(normal[yn]))
	}
	if 0 <= yvt && yvt < len(uv) {
		options = append(options, geom.VertexWithUV(uv[yvt]))
	}
	v2 := *geom.NewVertex(*geom.NewPoint(vertices[yv-1].X, vertices[yv-1].Y, vertices[yv-1].Z), options...)
	options = slices.Delete(options, 0, len(options))

	if 0 <= zn && zn < len(normal) {
		options = append(options, geom.VertexWithNormal(normal[zn]))
	}
	if 0 <= zvt && zvt < len(uv) {
		options = append(options, geom.VertexWithUV(uv[zvt]))
	}
	v3 := *geom.NewVertex(*geom.NewPoint(vertices[zv-1].X, vertices[zv-1].Y, vertices[zv-1].Z), options...)

	return *geom.NewTriangle(
		v1,
		v2,
		v3,
		obj.curColor,
	), nil

}
