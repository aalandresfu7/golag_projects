// Package main provides ...
package main

import "fmt"

type figura2D interface {
	area() float64
}

type cuadrado struct {
	base float64
}

type rectangulo struct {
	base   float64
	altura float64
}

func calcular(f figura2D) {
	fmt.Println("Area: ", f.area())
}

func (c cuadrado) area() float64 {
	return c.base * c.base
}

func (r rectangulo) area() float64 {
	return r.base * r.altura
}

func main() {
	myCuadrado := cuadrado{base: 2}
	myRectangulo := rectangulo{base: 2, altura: 4}
	calcular(myCuadrado)
	calcular(myRectangulo)

	// Lista Interfaces
	// un slice no puede declararse así: {1,"dsd", 2.32, true}
	// slice := []int{1, 3, 4, ,5} ó []string{"e", "rd", ".sd", ...}
	// En go podemos hacerlo con slice de interfaces
	myInterfaces := []interface{}{"Hola", 12, 4.33, true}
	fmt.Println(myInterfaces...)
}
