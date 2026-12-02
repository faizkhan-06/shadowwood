package player

import (
	"image"
	_ "image/png"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

func (p *Player) LoadIdleSprite(path string) error {
	img, err := loadImage(path)
	if err != nil {
		return err
	}

	p.IdleSprite = img
	return nil
}

func (p *Player) LoadWalkSprite(path string) error {
	img, err := loadImage(path)
	if err != nil {
		return err
	}

	p.WalkSprite = img
	return nil
}

func loadImage(path string) (*ebiten.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
}
