package world

import (
	"math"

	"github.com/faizkhan-06/shadowwood/internal/camera"
	"github.com/hajimehoshi/ebiten/v2"
)

type World struct {
	MapImage *ebiten.Image
}

func New(path string) (*World, error) {
	mapImage, err := Loadmap(path)
	if err != nil {
		return nil, err
	}

	return &World{
		MapImage: mapImage,
	}, nil
}

func (w *World) PixelWidth() float64 {
	if w.MapImage == nil {
		return 0
	}
	return float64(w.MapImage.Bounds().Dx())
}

func (w *World) PixelHeight() float64 {
	if w.MapImage == nil {
		return 0
	}
	return float64(w.MapImage.Bounds().Dy())
}

func (w *World) Draw(screen *ebiten.Image, cam *camera.Camera) {
	if w.MapImage == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(-cam.X), math.Round(-cam.Y))
	screen.DrawImage(w.MapImage, op)
}
