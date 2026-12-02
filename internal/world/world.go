package world

import (
	"image"
	"math"

	"github.com/faizkhan-06/shadowwood/internal/camera"
	"github.com/hajimehoshi/ebiten/v2"
)

type World struct {
	BottomImage *ebiten.Image
	TopImage    *ebiten.Image
	Colliders   []image.Rectangle
}

func New(path string) (*World, error) {
	bottomImg, topImg, colliders, err := Loadmap(path)
	if err != nil {
		return nil, err
	}

	return &World{
		BottomImage: bottomImg,
		TopImage:    topImg,
		Colliders:   colliders,
	}, nil
}

func (w *World) PixelWidth() float64 {
	if w.BottomImage == nil {
		return 0
	}
	return float64(w.BottomImage.Bounds().Dx())
}

func (w *World) PixelHeight() float64 {
	if w.BottomImage == nil {
		return 0
	}
	return float64(w.BottomImage.Bounds().Dy())
}

func (w *World) IsColliding(rect image.Rectangle) bool {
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

func (w *World) DrawBottom(screen *ebiten.Image, cam *camera.Camera) {
	if w.BottomImage == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(-cam.X), math.Round(-cam.Y))
	screen.DrawImage(w.BottomImage, op)
}

func (w *World) DrawTop(screen *ebiten.Image, cam *camera.Camera) {
	if w.TopImage == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(-cam.X), math.Round(-cam.Y))
	screen.DrawImage(w.TopImage, op)
}
