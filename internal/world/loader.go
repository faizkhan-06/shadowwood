package world

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/lafriks/go-tiled"
	"github.com/lafriks/go-tiled/render"
)

func Loadmap(path string) (*ebiten.Image, error) {
	tiledMap, err := tiled.LoadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load map: %w", err)
	}

	renderer, err := render.NewRenderer(tiledMap)
	if err != nil {
		return nil, fmt.Errorf("failed to create map renderer: %w", err)
	}

	if renderer.RenderVisibleLayers(); err != nil {
		return nil, fmt.Errorf("failed to render map: %w", err)
	}

	gameImage := ebiten.NewImageFromImage(renderer.Result)
	return gameImage, nil
}
