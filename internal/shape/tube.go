package shape

import "math"

type Tube struct {
	Radius uint64
	Height uint64
}

func NewTube(r, h uint64) Tube {
	return Tube{
		Radius: r,
		Height: h,
	}
}

func (t Tube) Area() float64 {
	rf := float64(t.Radius)
	hf := float64(t.Height)

	return (2 * math.Phi * rf * rf) + (2 * math.Phi * rf * hf)
}

func (t Tube) Volume() float64 {
	rf := float64(t.Radius)
	hf := float64(t.Height)

	return math.Phi * rf * rf * hf
}
