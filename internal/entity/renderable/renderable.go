package entity

import (
	"github.com/faizkhan-06/shadowwood/internal/camera"
	"github.com/hajimehoshi/ebiten/v2"
)

type Renderable interface {
	SortY() float64
	Draw(screen *ebiten.Image, cam *camera.Camera)
}
