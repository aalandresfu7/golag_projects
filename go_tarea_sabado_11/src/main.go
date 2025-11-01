package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

func main() {
	initMessageColor := color.New(color.Bold, color.FgHiGreen)
	infoColor := color.New(color.FgHiCyan)
	errorColor := color.New(color.Bold, color.FgHiRed)
	valorNoPermitErrorColor := color.New(color.FgHiRed)
	fmt.Println("Test")

	reader := bufio.NewReader(os.Stdin)

	initMessageColor.Println("Tabla de multiplicar del número dado")
	infoColor.Println("Ingrese por consola un número que se encuentre entre el 1 y el 10")
	numeroTexto, err := reader.ReadString('\n')
	if err != nil {
		errorColor.Printf("%v Error al ingresar calificación\n", err)
		return
	}
	numeroTexto = strings.TrimSpace(numeroTexto)
	numeroTexto = strings.ReplaceAll(numeroTexto, ",", ".")

	numeroMultiplicando, err := strconv.ParseInt(numeroTexto, 10, 64)
	if err != nil {
		errorColor.Printf("%v Error al convertir el dato ingresado, \n no es un número entero!", err)
		return
	}

	if numeroMultiplicando > 0 && numeroMultiplicando < 11 {
		executeTablaMultiplicar(numeroMultiplicando)
	} else {
		valorNoPermitErrorColor.Printf("Error: el valor %d está fuera \n del rango de valores permitidos!", numeroMultiplicando)
	}

}

func executeTablaMultiplicar(numeroMultiplicando int64) {
	headResponseColor := color.New(color.Bold, color.BgHiGreen)
	responseColor := color.New(color.Bold, color.FgGreen)
	multiplicandoTablaColor := color.New(color.Bold, color.FgHiYellow)
	operadorTablaColor := color.New(color.Bold, color.FgHiMagenta)
	multiplicadorTablaColor := color.New(color.Bold, color.FgHiBlue)
	productoTablaColor := color.New(color.Bold, color.FgHiGreen)
	multiplicadores := [10]int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	headResponseColor.Println("--------Tabla de Multiplicar--------")
	responseColor.Printf("--------Tabla del Número %d--------\n", numeroMultiplicando)
	for _, j := range multiplicadores {
		multiplicandoTablaColor.Printf("%d   ", numeroMultiplicando)
		operadorTablaColor.Print("X   ")
		multiplicadorTablaColor.Printf("%d   ", j)
		operadorTablaColor.Print("=   ")
		productoTablaColor.Printf("%d\n", numeroMultiplicando*j)
	}
	responseColor.Printf("--------Tabla del Número %d--------\n", numeroMultiplicando)
	headResponseColor.Println("--------Tabla de Multiplicar--------")

}
