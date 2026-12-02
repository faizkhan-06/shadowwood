package animation

type Animator struct {
	Animations map[AnimationKey]*Animation
	CurrentKey AnimationKey
}

func NewAnimator(animations map[AnimationKey]*Animation) *Animator {
	return &Animator{
		Animations: animations,
		CurrentKey: AnimationKey{
			State:     Idle,
			Direction: Down,
		},
	}
}

func (a *Animator) Play(state State, direction Direction) {
	key := AnimationKey{
		State:     state,
		Direction: direction,
	}

	if a.CurrentKey == key {
		return
	}

	anim, ok := a.Animations[key]
	if !ok || anim == nil {
		return
	}

	a.CurrentKey = key
	anim.Reset()
}

func (a *Animator) Update() {
	anim := a.Animations[a.CurrentKey]
	if anim != nil {
		anim.Update()
	}
}

func (a *Animator) CurrentAnimation() *Animation {
	return a.Animations[a.CurrentKey]

}
