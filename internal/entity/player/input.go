package player

import (
	"math"

	"github.com/faizkhan-06/shadowwood/internal/animation"
	"github.com/hajimehoshi/ebiten/v2"
)

func (p *Player) HandleInput() {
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

	// No movement
	if dx == 0 && dy == 0 {
		p.State = animation.Idle
		p.Animator.Play(p.State, p.Direction)
		return
	}

	// Normalize movement
	length := math.Sqrt(dx*dx + dy*dy)
	dx /= length
	dy /= length

	// Update position
	p.X += dx * p.Speed
	p.Y += dy * p.Speed

	// Update direction
	if math.Abs(dx) > math.Abs(dy) {
		if dx > 0 {
			p.Direction = animation.Right
		} else {
			p.Direction = animation.Left
		}
	} else {
		if dy > 0 {
			p.Direction = animation.Down // Moving down (+Y)
		} else {
			p.Direction = animation.Up // Moving up (-Y)
		}
	}

	p.State = animation.Walk
	p.Animator.Play(p.State, p.Direction)
}
func (p *Player) Update() {
	p.HandleInput()
	p.Animator.Update()
}
