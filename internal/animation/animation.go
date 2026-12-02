package animation

type Animation struct {
	StartX int
	StartY int

	FrameWidth  int
	FrameHeight int
	FrameCount  int

	CurrentFrame int
	Counter      int
	FrameSpeed   int

	Loop     bool
	Finished bool
}

func (a *Animation) Reset() {
	a.CurrentFrame = 0
	a.Counter = 0
	a.Finished = true
}

func (a *Animation) Update() {
	a.Counter++

	if a.Counter >= a.FrameSpeed {
		a.Counter = 0
		a.CurrentFrame++

		if a.CurrentFrame >= a.FrameCount {
			a.CurrentFrame = 0
		}
	}
}
