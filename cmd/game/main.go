package main

import (
	"log"

	"github.com/faizkhan-06/shadowwood/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	World *world.World
}

func NewGame() (*Game, error) {
	gameWorld, err := world.New("assets/maps/shadowwood.tmx")
	if err != nil {
		return nil, err
	}

	return &Game{
		World: gameWorld,
	}, nil
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.World.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 1280, 720
}

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("SHADOWWOOD: The Last Ninja")

	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
