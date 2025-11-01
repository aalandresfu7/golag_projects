package main

import "fmt"

// Usos de las keywords DEFER, BREAK, CONTINUE

func deferContinueBreakPractica() {
	deferPractica()
	continueBreakPractica()
}

func deferPractica() {
	// DEFER impide realizar la operación afectada por el defer
	// ejecuta todas las siguientes, luego de lo cual
	// ejecuta la operación afectada
	defer fmt.Println("Hola")
	fmt.Println("Mundo")
}

// Continue y Break
func continueBreakPractica() {
	for i := 0; i < 10; i++ {
		if i == 2 {
			fmt.Println("Con el valor 2 no se imprime un valor actual")
			continue
		}
		if i == 8 {
			fmt.Println("Break")
			break
		}
		fmt.Println("Valor actual: ", i)
	}
}
