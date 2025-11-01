package main

import (
	"fmt"
	"log"
	"strconv"
)

func condicional() {
	valor1 := 2
	valor2 := 2

	if valor1 == 1 {
		fmt.Println("Es 1")
	} else {
		fmt.Println("NO Es 1")
	}

	//  With AND
	if valor1 == 1 && valor2 == 2 {
		fmt.Println("Es Verdad!")
	}
	// With OR
	if valor1 == 0 || valor2 == 2 {
		fmt.Println("Es verdad, OR")
	}

	// Convertir texto a Número
	value, err := strconv.Atoi("53")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Value ingresado: ", value)

	if isPar(4) {
		fmt.Println("Es PAR")
	} else {
		fmt.Println("Es IMPAR")
	}

	if isLoginValido("aanderson", "aandersontest1") {
		fmt.Println("Datos válidos, accedo concedido!")
	} else {
		fmt.Println("Acceso denegado!")
	}
}

func isPar(numeroNoValidado int) bool {
	return numeroNoValidado%2 == 0
}

func isLoginValido(usuario string, contrasena string) bool {
	usuariosExistentes := []string{"aanderson", "bbrown",
		"gcarlin", "alandres7"}
	contrasenasExistentes := []string{"aandersontest1", "bbrowntest2",
		"gcarlintest3", "val34Su*"}
	usuarioValido := false
	ubicacionUsuario := -1
	contrasenaValida := false
	for i, usuarioExistente := range usuariosExistentes {
		if usuarioExistente == usuario {
			usuarioValido = true
			ubicacionUsuario = i
		}
	}
	if usuarioValido {
		if contrasenasExistentes[ubicacionUsuario] == contrasena {
			contrasenaValida = true
		}
	}
	return usuarioValido && contrasenaValida
}
