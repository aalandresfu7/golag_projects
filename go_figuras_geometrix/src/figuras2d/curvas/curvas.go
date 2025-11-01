// Package go_figuras_geometrix/src/figuras2d/curvas provides ...
package curvas

import (
	"fmt"
	"math"
)

type Curvas2d interface {
	area() float64
}

func CalcularArea(c2d Curvas2d) {
	fmt.Println("Area: ", c2d.area())
}

type Circulo struct {
	Radio float64
}

func (c Circulo) area() float64 {
	return math.Pi * math.Pow(c.Radio, 2)
}

type Elipse struct {
	LongitudSemiEjeMayor float64
	LongitudSemiEjeMenor float64
}

func (e Elipse) area() float64 {
	return math.Pi * e.LongitudSemiEjeMayor * e.LongitudSemiEjeMenor
}

type Parabola struct {
	Base   float64
	Altura float64
}

func (p Parabola) area() float64 {
	return 2 * p.Base * p.Altura / 3
}
