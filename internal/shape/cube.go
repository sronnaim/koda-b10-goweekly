package shape

type Cube struct {
	Side uint64
}

func NewCube(s uint64) Cube {
	return Cube{
		Side: s,
	}
}

func (c Cube) Area() float64 {
	sf := float64(c.Side)

	return 6 * sf * sf
}

func (c Cube) Volume() float64 {
	sf := float64(c.Side)

	return sf * sf * sf
}
