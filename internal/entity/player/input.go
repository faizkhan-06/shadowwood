package player

import (
	"math"

	"github.com/faizkhan-06/shadowwood/internal/animation"
	"github.com/faizkhan-06/shadowwood/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
)

// In internal/entity/player/input.go
func (p *Player) HandleInput(w *world.World) {
	var dx, dy float64

	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		dx--
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		dx++
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		dy--
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) {
		dy++
	}

	if dx == 0 && dy == 0 {
		p.State = animation.Idle
		p.Animator.Play(p.State, p.Direction)
		return
	}

	length := math.Sqrt(dx*dx + dy*dy)
	dx /= length
	dy /= length

	// Check X movement independently
	nextX := p.X + dx*p.Speed
	if !w.IsColliding(p.HitboxAt(nextX, p.Y)) {
		p.X = nextX
	}

	// Check Y movement independently
	nextY := p.Y + dy*p.Speed
	if !w.IsColliding(p.HitboxAt(p.X, nextY)) {
		p.Y = nextY
	}

	if math.Abs(dx) > math.Abs(dy) {
		if dx > 0 {
			p.Direction = animation.Right
		} else {
			p.Direction = animation.Left
		}
	} else {
		if dy > 0 {
			p.Direction = animation.Down
		} else {
			p.Direction = animation.Up
		}
	}

	p.State = animation.Walk
	p.Animator.Play(p.State, p.Direction)
}

func (p *Player) Update(w *world.World) {
	p.HandleInput(w)
	p.Animator.Update()
}
