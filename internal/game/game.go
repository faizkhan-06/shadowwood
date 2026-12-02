package game

import (
	"sort"

	"github.com/faizkhan-06/shadowwood/internal/animation"
	"github.com/faizkhan-06/shadowwood/internal/camera"
	"github.com/faizkhan-06/shadowwood/internal/entity/player"
	"github.com/faizkhan-06/shadowwood/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ScreenWidth  = 426
	ScreenHeight = 240
)

type Renderable interface {
	SortY() float64
	Draw(screen *ebiten.Image, cam *camera.Camera)
}

type Game struct {
	World  *world.World
	Player *player.Player
	Camera *camera.Camera
}

func NewGame() (*Game, error) {
	gameWorld, err := world.New("assets/maps/shadowwood.tmx")
	if err != nil {
		return nil, err
	}

	p := &player.Player{
		X:         784,
		Y:         864,
		Speed:     1.5,
		State:     animation.Idle,
		Direction: animation.Down,
	}

	if err := p.LoadIdleSprite("assets/sprites/player/animations/idle.png"); err != nil {
		return nil, err
	}

	if err := p.LoadWalkSprite("assets/sprites/player/animations/walk.png"); err != nil {
		return nil, err
	}

	p.SetupAnimations()

	cam := camera.NewCamera(ScreenWidth, ScreenHeight, gameWorld.PixelWidth(), gameWorld.PixelHeight())

	// Snap camera to player immediately on spawn (clamped to map bounds)
	cam.X = p.X + 8 - ScreenWidth/2
	cam.Y = p.Y + 8 - ScreenHeight/2
	cam.Follow(p.X, p.Y, 16, 16)

	return &Game{
		World:  gameWorld,
		Player: p,
		Camera: cam,
	}, nil
}

func (g *Game) Update() error {
	g.Player.Update(g.World)
	g.Camera.Follow(g.Player.X, g.Player.Y, 16, 16)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Ground and lower layers
	g.World.DrawBottom(screen, g.Camera)

	// 2. Y-sorted entities (Player, NPCs, Enemies)
	renderables := []Renderable{
		g.Player,
	}

	sort.Slice(renderables, func(i, j int) bool {
		return renderables[i].SortY() < renderables[j].SortY()
	})

	for _, r := range renderables {
		r.Draw(screen, g.Camera)
	}

	// 3. Tree tops, roofs, and foreground layers
	g.World.DrawTop(screen, g.Camera)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
