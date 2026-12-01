package world

import "github.com/hajimehoshi/ebiten/v2"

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

func (w *World) Draw(screen *ebiten.Image) {
	screen.DrawImage(w.MapImage, nil)
}
