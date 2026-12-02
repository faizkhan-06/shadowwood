package world

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/lafriks/go-tiled"
	"github.com/lafriks/go-tiled/render"
)

func Loadmap(path string) (*ebiten.Image, *ebiten.Image, []image.Rectangle, error) {
	var colliders []image.Rectangle

	tiledMap, err := tiled.LoadFile(path)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load map: %w", err)
	}

	renderer, err := render.NewRenderer(tiledMap)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create map renderer: %w", err)
	}
	defer renderer.Clear()

	// 1. Render all visible layers BELOW the player into BottomImage
	for i, layer := range tiledMap.Layers {
		if !layer.Visible || layer.Name == "Collision" || layer.Name == "AbovePlayer" {
			continue
		}
		if err := renderer.RenderLayer(i); err != nil {
			return nil, nil, nil, fmt.Errorf("failed to render bottom layer %s: %w", layer.Name, err)
		}
	}
	bottomImage := ebiten.NewImageFromImage(renderer.Result)

	renderer.Clear()

	// 2. Render "AbovePlayer" layer into TopImage
	for i, layer := range tiledMap.Layers {
		if !layer.Visible || layer.Name != "AbovePlayer" {
			continue
		}
		if err := renderer.RenderLayer(i); err != nil {
			return nil, nil, nil, fmt.Errorf("failed to render AbovePlayer layer: %w", err)
		}
	}
	topImage := ebiten.NewImageFromImage(renderer.Result)

	// 3. Extract colliders from Object Layer named "Collisions"
	for _, group := range tiledMap.ObjectGroups {
		if group.Name == "Collisions" {
			for _, obj := range group.Objects {
				colliders = append(colliders, image.Rect(
					int(obj.X), int(obj.Y),
					int(obj.X+obj.Width), int(obj.Y+obj.Height),
				))
			}
		}
	}

	// 4. Extract colliders from "Collision" and "TreesAndLargeObjects" tile layers
	for _, layer := range tiledMap.Layers {
		if layer.Name == "Collision" || layer.Name == "TreesAndLargeObjects" {
			for y := 0; y < tiledMap.Height; y++ {
				for x := 0; x < tiledMap.Width; x++ {
					tile := layer.Tiles[y*tiledMap.Width+x]
					if tile != nil && !tile.IsNil() {
						colliders = append(colliders, image.Rect(
							x*tiledMap.TileWidth,
							y*tiledMap.TileHeight,
							(x+1)*tiledMap.TileWidth,
							(y+1)*tiledMap.TileHeight,
						))
					}
				}
			}
		}
	}

	return bottomImage, topImage, colliders, nil
}
