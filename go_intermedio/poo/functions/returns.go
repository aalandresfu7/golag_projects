package main

import "fmt"

/*
Y si la cantidad de parámetros
aumenta?
func sum(a, b int) int {
	return a + b
}
	La opción es como sigue a continuación
*/

func sum(values ...int) int {
	total := 0
	for _, num := range values {
		total += num
	}
	return total
}

func printNames(names ...string) {
	for _, name := range names {
		fmt.Print(name, " ")
	}
	fmt.Print("\n")
}

func main() {
	fmt.Println(sum(1))
	fmt.Println(sum(1, 2))
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum(1, 2, 3, 4))
	fmt.Println(sum(1, 2, 3, 4, 5))
	printNames("Ageo")
	printNames("Ageo", "Andrés")
	printNames("Ageo", "Andrés", "Fuentes")
	printNames("Ageo", "Andrés", "Fuentes", "Meriño")
	fmt.Println(getValues(3))
	fmt.Println(getValuesEnVars(3))
}

// Opción a para múltiples retornos
func getValues(x int) (int, int, int) {
	return 2 * x, 3 * x, 4 * x
}

// Opción b para múltiples retornos
func getValuesEnVars(x int) (double int, triple int, quad int) {
	double = 2 * x
	triple = 3 * x
	quad = 4 * x
	return
}
