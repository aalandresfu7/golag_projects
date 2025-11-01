package figuras2d

import "fmt"

type figuras2d interface {
	area() float64
}

func CalcularArea(f2d figuras2d) {
	fmt.Println("Area: ", f2d.area())
}
