package camera

import "math"

type Camera struct {
	X, Y         float64
	ScreenWidth  float64
	ScreenHeight float64
	WorldWidth   float64
	WorldHeight  float64
	SmoothSpeed  float64
}

func NewCamera(screenW, screenH, worldW, worldH float64) *Camera {
	return &Camera{
		ScreenWidth:  screenW,
		ScreenHeight: screenH,
		WorldWidth:   worldW,
		WorldHeight:  worldH,
		SmoothSpeed:  0.15,
	}
}

func (c *Camera) Follow(targetX, targetY, targetW, targetH float64) {
	desiredX := targetX + targetW/2 - c.ScreenWidth/2
	desiredY := targetY + targetH/2 - c.ScreenHeight/2

	if c.SmoothSpeed > 0 && c.SmoothSpeed < 1 {
		c.X += (desiredX - c.X) * c.SmoothSpeed
		c.Y += (desiredY - c.Y) * c.SmoothSpeed
	} else {
		c.X = desiredX
		c.Y = desiredY
	}
	if c.WorldWidth > c.ScreenWidth {
		c.X = math.Max(0, math.Min(c.X, c.WorldWidth-c.ScreenWidth))
	}
	if c.WorldHeight > c.ScreenHeight {
		c.Y = math.Max(0, math.Min(c.Y, c.WorldHeight-c.ScreenHeight))
	}
}
