package player

import (
	"image"
	"math"

	"github.com/faizkhan-06/shadowwood/internal/animation"
	"github.com/faizkhan-06/shadowwood/internal/camera"
	"github.com/hajimehoshi/ebiten/v2"
)

func (p *Player) Draw(screen *ebiten.Image, cam *camera.Camera) {
	anim := p.Animator.CurrentAnimation()
	if anim == nil {
		return
	}

	var sprite *ebiten.Image
	switch p.State {
	case animation.Idle:
		sprite = p.IdleSprite
	case animation.Walk:
		sprite = p.WalkSprite
	}

	if sprite == nil {
		return
	}

	x := anim.StartX
	y := anim.StartY + anim.CurrentFrame*anim.FrameHeight

	frameRect := image.Rect(x, y, x+anim.FrameWidth, y+anim.FrameHeight)
	frame := sprite.SubImage(frameRect).(*ebiten.Image)

	op := &ebiten.DrawImageOptions{}
	// Offset player position by camera position
	op.GeoM.Translate(math.Round(p.X-cam.X), math.Round(p.Y-cam.Y))

	screen.DrawImage(frame, op)
}
