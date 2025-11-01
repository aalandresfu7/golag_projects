package main

import "fmt"

// Funciones variadicas

func sumar(numeros ...int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

// Funciones recursivas
func cuentaRegresiva(num int) {
	if num == 0 {
		fmt.Println("Despegue!")
		return
	}
	fmt.Println(num)
	cuentaRegresiva(num - 1)
}

func main() {
	// Funciones anónimas
	mensaje := func() {
		fmt.Println("Hola desde una función anónima")
	}
	func() {
		fmt.Println("Hola desde una función anónima")
	}()
	func(nombre string) {
		fmt.Printf("Hola %s, saludos desde una función anónima", nombre)
	}("Ageo")
	// --------------------
	mensaje()
	cuentaRegresiva(5)
	fmt.Println("Suma de dos números: ", sumar(3, 5))
	fmt.Println("Suma de dos números: ", sumar(3, 5, 10))
	fmt.Println("Suma de dos números: ", sumar(3, 5, 18, 30, 23))
	fmt.Println("Suma de dos números: ", sumar(3, 5, 23, 40, 45, 50))
	fmt.Println("Suma de dos números: ", sumar(3, 5, 5, 5, 7, 9, 6))
	p := promedio(8.9, 4.5, 6.7, 9.7)
	func(resultado float64) {
		if resultado >= 6 {
			fmt.Println("Aprobado con: ", resultado)
		} else {
			fmt.Println("Reprobado con: ", resultado)
		}
	}(p)
}

func promedio(numeros ...float64) float64 {
	total := 0.0
	for _, n := range numeros {
		total += n
	}
	return total / float64(len(numeros))
}
