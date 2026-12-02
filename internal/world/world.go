package world

import (
	"image"
	"math"

	"github.com/faizkhan-06/shadowwood/internal/camera"
	"github.com/hajimehoshi/ebiten/v2"
)

type World struct {
	MapImage  *ebiten.Image
	Colliders []image.Rectangle
}

func New(path string) (*World, error) {
	mapImage, colliders, err := Loadmap(path)
	if err != nil {
		return nil, err
	}

	return &World{
		MapImage:  mapImage,
		Colliders: colliders,
	}, nil
}

func (w *World) IsColliding(rect image.Rectangle) bool {
	// Keep player inside map edges
	if rect.Min.X < 0 || rect.Min.Y < 0 ||
		rect.Max.X > int(w.PixelWidth()) || rect.Max.Y > int(w.PixelHeight()) {
		return true
	}

	for _, c := range w.Colliders {
		if rect.Overlaps(c) {
			return true
		}
	}
	return false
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
