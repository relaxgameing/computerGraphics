package texture

import (
	"image"
	"os"

	_ "image/jpeg"
	_ "image/png"

	"github.com/charmbracelet/log"
	"github.com/veandco/go-sdl2/sdl"
)

type Texture struct {
	image image.Image
	path  string
}

func NewTexture(path string) *Texture {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal("Error opening file", "path", path, "err", err)
	}

	img, _, err := image.Decode(file)
	if err != nil {
		log.Fatal("Error Decoding file", "err", err)
	}

	return &Texture{
		image: img,
		path:  path,
	}
}

func (t *Texture) ColorAt(u, v float32) sdl.Color {
	r, g, b, a := t.image.At(int(u*float32(t.image.Bounds().Dx())), int(v*float32(t.image.Bounds().Dy()))).RGBA()
	return sdl.Color{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: uint8(a),
	}
}
