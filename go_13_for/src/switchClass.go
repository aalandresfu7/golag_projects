package main

import "fmt"

func pruebasSwitch() {
	parSwitch(6)
	divisiblePorTresSwitch(3)
	switchSinCondicion(123)
}

func parSwitch(numero int) {
	modulo := numero % 2
	switch modulo {
	case 0:
		fmt.Println("Es PAR")
	default:
		fmt.Println("Es IMPAR")
	}
}

func divisiblePorTresSwitch(numero int) {
	switch modulo := numero % 3; modulo {
	case 0:
		fmt.Println("Es divisible por 3")
	default:
		fmt.Println("No Es divisible por 3")
	}
}

func switchSinCondicion(numero int) {
	switch {
	case numero > 100:
		fmt.Println("Es Mayor a 100")
	case numero < 0:
		fmt.Println("Es Mayor a 0")
	default:
		fmt.Println("No Condición!")

	}
}
