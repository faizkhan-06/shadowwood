package world

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/lafriks/go-tiled"
	"github.com/lafriks/go-tiled/render"
)

func Loadmap(path string) (*ebiten.Image, []image.Rectangle, error) {
	var colliders []image.Rectangle

	tiledMap, err := tiled.LoadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load map: %w", err)
	}

	renderer, err := render.NewRenderer(tiledMap)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create map renderer: %w", err)
	}
	defer renderer.Clear()

	if err := renderer.RenderVisibleLayers(); err != nil {
		return nil, nil, fmt.Errorf("failed to render map layers: %w", err)
	}

	gameImage := ebiten.NewImageFromImage(renderer.Result)

	// Extract colliders from Object Layer named "Collisions"
	for _, group := range tiledMap.ObjectGroups {
		if group.Name == "Collisions" {
			for _, obj := range group.Objects {
				rect := image.Rect(
					int(obj.X),
					int(obj.Y),
					int(obj.X+obj.Width),
					int(obj.Y+obj.Height),
				)
				colliders = append(colliders, rect)
			}
		}
	}

	// Extract colliders from Tile Layer named "Collision"
	for _, layer := range tiledMap.Layers {
		if layer.Name == "Collision" {
			for y := 0; y < tiledMap.Height; y++ {
				for x := 0; x < tiledMap.Width; x++ {
					tile := layer.Tiles[y*tiledMap.Width+x]
					if tile != nil && !tile.IsNil() {
						rect := image.Rect(
							x*tiledMap.TileWidth,
							y*tiledMap.TileHeight,
							(x+1)*tiledMap.TileWidth,
							(y+1)*tiledMap.TileHeight,
						)
						colliders = append(colliders, rect)
					}
				}
			}
		}
	}

	return gameImage, colliders, nil
}
