package main

import (
	"fmt"
	"strings"
)

func recorridoSlice() {
	getRecorridoSlice()
	isPalindromo("Casac")
}

func getRecorridoSlice() {
	slice := []string{"hola", "que", "hace"}
	for i, valor := range slice {
		fmt.Println(i, valor)
	}
}

func isPalindromo(text string) {
	var textReverse string
	for i := len(text) - 1; i >= 0; i-- {
		textReverse += string(text[i])
	}
	fmt.Println("TEXTO", text)
	fmt.Println("TEXTO REVERSO", textReverse)
	if strings.EqualFold(text, textReverse) {
		fmt.Println("Es un Palíndromo!!!")
	} else {
		fmt.Println("No es un Palíndromo!!!")
	}
}
