package main

import (
	"fmt"
	"math"
)

func main6() {
	fmt.Println("Hola Usuario, Por favor ingresa tu calificación final ")
	var calificacionFinal int
	fmt.Sscanln("Por favor ingresa tu calificación final (0 a 100)", &calificacionFinal)
	switch {
	case calificacionFinal < 60:
		fmt.Println("Reprobado")
	case calificacionFinal >= 60 && calificacionFinal < 80:
		fmt.Println("Aprobado")
	case calificacionFinal >= 80 && calificacionFinal < 90:
		fmt.Println("Notable")
	case calificacionFinal >= 90 && calificacionFinal <= 100:
		fmt.Println("Excelente")
	}
}
func main5() {
	var edad int = 70
	if edad >= 5 && edad < 13 {
		fmt.Println("Eres un niño")
	} else if edad >= 13 && edad < 18 {
		fmt.Println("Eres un adoslescente")
	} else if edad >= 18 && edad < 65 {
		fmt.Println("Eres un Adulto")
	} else {
		fmt.Println("Eres un adulto mayor")
	}

	if numero := 10; numero%2 == 0 {
		fmt.Println("El número es par")
	} else {
		fmt.Println("El número es impar")
	}

	dia := "lunes"
	switch dia {
	case "Lunes":
		fmt.Println("Inicio de semana")
	case "Sabado", "Domingo":
		fmt.Println("Fin de semana")
	default:
		fmt.Println("Dia Normal")
	}
}

func main4() {
	nombre := "Ageo"
	apellido := "Fuentes"
	n1, n2, n3 := 8.5, 9.0, 7.5
	asistencia := 0.92

	total := n1 + n2 + n3
	promedio := total / 3
	nombreCompleto := nombre + " " + apellido

	esRegular := (promedio >= 6.0) && (asistencia >= 0.75)
	excelente := (promedio >= 9.0) || ((promedio >= 8.5) && (asistencia >= 0.75))

	// Reporte del alumno
	fmt.Println("===============================")
	fmt.Println("Reporte del Alumno")
	fmt.Println("Nombre: ", nombreCompleto)
	fmt.Println("Promedio: ", promedio)
	fmt.Println("Asistencia: ", asistencia*100)
	fmt.Println("Es Regular: ", esRegular)
	fmt.Println("Es Excelente: ", excelente)
}

func getAreaRectangulo(base, altura float64) float64 {
	return base * altura
}

func getAreaTrapecio(baseMayor, baseMenor, altura float64) float64 {
	return ((baseMayor + baseMenor) * altura) / 2
}

func getAreaCirculo(radio float64) float64 {
	return math.Pi * math.Pow(radio, 2)
}

func normalFunction(message string) {
	fmt.Println(message)
}

func tripleArgument(a, b int, c string) {
	fmt.Println(a, b, c)
}

func returnValue(a int) int {
	return a * 2
}

func doubleReturn(a int) (c, d int) {
	return a, a * 2
}

func main3() {
	const baseRectangulo float64 = 6.4
	const alturaRectangulo = 3.7
	fmt.Println("Área del rectángulo: ",
		getAreaRectangulo(baseRectangulo, alturaRectangulo))
	const baseMayorTrapecio = 6.012
	const baseMenorTrapecio float64 = 3.8
	const alturaTrapecio = 4.23
	fmt.Println("Área del Trapecio: ",
		getAreaTrapecio(baseMayorTrapecio, baseMenorTrapecio, alturaTrapecio))
	const radioCirculo float64 = 2.5
	fmt.Println("Área del Círculo: ",
		getAreaCirculo(radioCirculo))
	main2()
	normalFunction("Hola Mundo")
	normalFunction("Hola Mundo 2")
	normalFunction("Hola Mundo 3")
	tripleArgument(1, 2, "Hola")
	value := returnValue(2)
	fmt.Println("Value de función con valor de retorno: ", value)
	value1, value2 := doubleReturn(4)
	fmt.Println("Value1 y value2: ", value1, value2)
	value3, _ := doubleReturn(4)
	fmt.Println("Value3: ", value3)
}

func main2() {

	// Declaración de constantes
	const pi float64 = 3.14
	const pi2 = 3.14

	fmt.Println("pi: ", pi)
	fmt.Println("pi2: ", pi2)

	// Declaración de variables enteras
	/*los dos puntos nos permiten decir que esa variable no ha sido declarada
	anteriormente. el igual dice que fue creada anteriormente
	*/
	base := 12
	var altura int = 14
	var area int

	fmt.Println(base, altura, area)

	// Zero values es un valor por defecto que va a tener una variable cuando la creamos
	// y no le asignamos ningún valor
	// algunos lenguajes asignan Non o Null pero en el caso de Go el le asigna
	// un valor por default
	var a int
	var b float64
	var c string
	var d bool

	fmt.Println(a, b, c, d)

	// Área Cuadrado
	const baseCuadrado = 10
	areaCuadrado := baseCuadrado * baseCuadrado
	fmt.Println("Área Cuadrado: ", areaCuadrado)

	fmt.Println("----------------------------------------")
	fmt.Println("----------------------------------------")
	fmt.Println("----------------------------------------")

	x := 10
	y := 50

	// Suma
	result := x + y
	fmt.Println("Suma: ", result)

	// Resta
	result = y - x
	fmt.Println("Resta: ", result)

	// Multiplicación
	result = y * x
	fmt.Println("Multiplicación: ", result)

	// División
	result = y / x
	fmt.Println("División: ", result)

	// Residuo
	result = y % x
	fmt.Println("Módulo: ", result)

	// Incremental
	x++
	fmt.Println("Incremental: ", x)

	// Decremental
	x--
	fmt.Println("Decremental: ", x)

	// Retos
	// Área de un rectángulo, Trapecio y de un Círculo
	const baseRectangulo = 6
	const alturaRectangulo = 3
	areaRectangulo := baseRectangulo * alturaRectangulo
	fmt.Println("Área de un Rectángulo: ", areaRectangulo)

	const baseMayorTrapecio = 6
	const baseMenorTrapecio = 3
	const alturaTrapecio = 4
	areaTrapecio := ((baseMayorTrapecio + baseMenorTrapecio) * alturaTrapecio) / 2
	fmt.Println("Área de un Trapecio: ", areaTrapecio)

	const radioCirculo = 9
	areaCirculo := math.Pi * math.Pow(radioCirculo, 2)
	fmt.Println("PI: ", math.Pi)
	fmt.Println("Radio del Círculo al cuadrado: ", math.Pow(radioCirculo, 2))
	fmt.Println("Área del círculo: ", areaCirculo)

	/*
		int = depende del sistema operativo
		int8 = 8bits = -128 a 127
		int16 = 16bits = -2^15 a 2^15-1
		int32 = 32 bits = -2^31 a 2^31-1
		int64 = 64 bits = -2^63 a 2^63-1

		uint = depende del sistema operativo
		uint8 = 8bits = 0 a 2^8-1
		uint16 = 16bits = 0 a 2^16-1
		uint32 = 32 bits = 0 a 2^32-1
		uint64 = 64 bits = 0 a 2^64-1
	*/

	helloMessage := "Hello"
	worldMessage := "World"
	fmt.Println(helloMessage, worldMessage)
	fmt.Println(helloMessage, worldMessage)
	// Printf
	nombre := "Platzi"
	cursos := 500
	fmt.Printf("%s tiene más de %d cursos\n", nombre, cursos)
	fmt.Printf("%v tiene más de %v cursos\n", nombre, cursos)

	message := fmt.Sprintf("%s tiene más de %d cursos", nombre, cursos)
	fmt.Println(message)

	// Imprimir el tipo de dato de una variable
	fmt.Printf("helloMessage: %T\n", helloMessage)
	fmt.Printf("Cursos: %T\n", cursos)

}
