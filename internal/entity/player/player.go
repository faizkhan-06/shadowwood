package player

import (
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
