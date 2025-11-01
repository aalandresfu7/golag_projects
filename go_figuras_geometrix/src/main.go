// Package main provides ...
package main

import (
	curvas "go_figuras_geometrix/src/figuras2d/curvas"
	"go_figuras_geometrix/src/figuras2d/poligonos"
)

func main() {
	circulo1 := curvas.Circulo{Radio: 12}
	elipse1 := curvas.Elipse{LongitudSemiEjeMayor: 2, LongitudSemiEjeMenor: 3}
	parabola1 := curvas.Parabola{Base: 3, Altura: 4}
	curvas.CalcularArea(circulo1)
	curvas.CalcularArea(elipse1)
	curvas.CalcularArea(parabola1)
	triangulo1 := poligonos.Triangulo{Base: 2, Altura: 3}
	cuadrado1 := poligonos.Cuadrado{Lado: 4}
	trapecio1 := poligonos.Trapecio{BaseMayor: 5, BaseMenor: 3, Altura: 4}
	pentagono1 := poligonos.Poligonos5Plus{Lado: 4, CantidadLados: 5, Apotema: 6}
	poligonos.CalcularArea(triangulo1)
	poligonos.CalcularArea(cuadrado1)
	poligonos.CalcularArea(trapecio1)
	poligonos.CalcularArea(pentagono1)
}
