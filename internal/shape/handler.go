package shape

import (
	"fmt"
	"math"
)

func HandleShape() {
	tubes := []Tube{
		NewTube(1, 1),
		NewTube(3, 5),
		NewTube(10, 10),
		NewTube(2, 100),
		NewTube(100, 2),
		NewTube(0, 5),
		NewTube(5, 0),
		NewTube(0, 0),
		NewTube(math.MaxUint64, math.MaxUint64),
	}

	for _, t := range tubes {
		a, v := SCalc(t)

		fmt.Println("=============================================================================")
		fmt.Printf("Radius: %d,\tHeight: %d\nArea: %.2f\tVolume: %.2f\n", t.Radius, t.Height, a, v)
		fmt.Println("=============================================================================")
	}

	cubes := []Cube{
		NewCube(1),
		NewCube(2),
		NewCube(5),
		NewCube(10),
		NewCube(1000),
		NewCube(0),
		NewCube(math.MaxUint64),
	}

	for _, c := range cubes {
		a, v := SCalc(c)

		fmt.Println("=============================================================================")
		fmt.Printf("Side: %d\nArea: %.2f\tVolume: %.2f\n", c.Side, a, v)
		fmt.Println("=============================================================================")
	}

}
