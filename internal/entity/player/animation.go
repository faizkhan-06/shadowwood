package player

import "github.com/faizkhan-06/shadowwood/internal/animation"

func (p *Player) SetupAnimations() {
	animations := make(map[animation.AnimationKey]*animation.Animation)

	// Idle - Down (Column 0)
	animations[animation.AnimationKey{
		State:     animation.Idle,
		Direction: animation.Down,
	}] = &animation.Animation{
		StartX:      0,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  1,
		FrameSpeed:  10,
	}

	// Idle - Up (Column 1)
	animations[animation.AnimationKey{
		State:     animation.Idle,
		Direction: animation.Up,
	}] = &animation.Animation{
		StartX:      16,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  1,
		FrameSpeed:  10,
	}

	// Idle - Left (Column 2)
	animations[animation.AnimationKey{
		State:     animation.Idle,
		Direction: animation.Left,
	}] = &animation.Animation{
		StartX:      32,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  1,
		FrameSpeed:  10,
	}

	// Idle - Right (Column 3)
	animations[animation.AnimationKey{
		State:     animation.Idle,
		Direction: animation.Right,
	}] = &animation.Animation{
		StartX:      48, // Was 64 (out of bounds for a 64px wide sheet!)
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  1,
		FrameSpeed:  10,
	}

	// Walk - Down (Column 0)
	animations[animation.AnimationKey{
		State:     animation.Walk,
		Direction: animation.Down,
	}] = &animation.Animation{
		StartX:      0,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  4,
		FrameSpeed:  8,
	}

	// Walk - Up (Column 1)
	animations[animation.AnimationKey{
		State:     animation.Walk,
		Direction: animation.Up,
	}] = &animation.Animation{
		StartX:      16,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  4,
		FrameSpeed:  8,
	}

	// Walk - Left (Column 2)
	animations[animation.AnimationKey{
		State:     animation.Walk,
		Direction: animation.Left,
	}] = &animation.Animation{
		StartX:      32,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  4,
		FrameSpeed:  8,
	}

	// Walk - Right (Column 3)
	animations[animation.AnimationKey{
		State:     animation.Walk,
		Direction: animation.Right,
	}] = &animation.Animation{
		StartX:      48,
		StartY:      0,
		FrameWidth:  16,
		FrameHeight: 16,
		FrameCount:  4,
		FrameSpeed:  8,
	}

	p.Animator = animation.NewAnimator(animations)
}
