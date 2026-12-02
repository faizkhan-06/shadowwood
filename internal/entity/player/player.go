package player

import (
	"image"
	"math"

	"github.com/faizkhan-06/shadowwood/internal/animation"
	"github.com/hajimehoshi/ebiten/v2"
)

type Player struct {
	X         float64
	Y         float64
	Speed     float64
	Direction animation.Direction
	State     animation.State
	Animator  *animation.Animator

	IdleSprite *ebiten.Image
	WalkSprite *ebiten.Image
}

func (p *Player) HitboxAt(x, y float64) image.Rectangle {
	minX := int(math.Round(x)) + 3
	minY := int(math.Round(y)) + 10
	return image.Rect(minX, minY, minX+10, minY+6)
}

func (p *Player) SortY() float64 {
	return p.Y + 16 // Bottom of the 16x16 sprite
}
