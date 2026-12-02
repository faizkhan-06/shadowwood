package animation

type State int

const (
	Idle State = iota
	Walk
	Run
	Attack
	Jump
	Die
)
