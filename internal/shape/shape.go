package shape

type IShape interface {
	Area() float64
	Volume() float64
}

func SCalc(s IShape) (area, volume float64) {
	area = s.Area()
	volume = s.Volume()
	return area, volume
}
