package poligonos

import (
	"fmt"
	"math"
)

type Poligonos interface {
	area() float64
}

func CalcularArea(p Poligonos) {
	fmt.Println("Area: ", p.area())
}

type Triangulo struct {
	Base   float64
	Altura float64
}

func (t Triangulo) area() float64 {
	return t.Base * t.Altura / 2
}

type Cuadrado struct {
	Lado float64
}

func (c Cuadrado) area() float64 {
	return math.Pow(c.Lado, 2)
}

type Rectangulo struct {
	Base   float64
	Altura float64
}

func (r Rectangulo) area() float64 {
	return r.Base * r.Altura
}

type Trapecio struct {
	BaseMayor float64
	BaseMenor float64
	Altura    float64
}

func (t Trapecio) area() float64 {
	return (t.BaseMayor + t.BaseMenor) * t.Altura / 2
}

type Poligonos5Plus struct {
	Lado          float64
	CantidadLados float64
	Apotema       float64
}

func (p Poligonos5Plus) area() float64 {
	if p.CantidadLados < 5 {
		fmt.Println("La cantidad de lados no puede ser inferior a 5")
		return 0
	}
	return p.Lado * p.CantidadLados * p.Apotema / 2
}
