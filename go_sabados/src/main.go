package main

/*
go mod init go_sabados
go mod tidy
https://mariomenjr.com/blog/2023/10/01/como-empezar-un-project-en-go/
https://go-dev.translate.goog/doc/tutorial/create-module?_x_tr_sl=en&_x_tr_tl=es&_x_tr_hl=es&_x_tr_pto=tc

*/

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

func main() {
	title := color.New(color.Bold, color.FgHiWhite)
	ok := color.New(color.Bold, color.FgHiGreen)
	warn := color.New(color.FgHiYellow)
	bad := color.New(color.Bold, color.FgHiRed)
	info := color.New(color.FgHiCyan)

	reader := bufio.NewReader(os.Stdin)

	title.Println("Clasificación de Calificaciones")

	fmt.Println("Ingrese el nombre completo del alumno: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		info.Printf("%v Error al ingresar nombre\n", err)
		return
	}
	name = strings.TrimSpace(name)

	fmt.Println("Ingresa tu calificación (0-100): ")
	line, err := reader.ReadString('\n')
	if err != nil {
		info.Printf("%v Error al ingresar calificación\n", err)
		return
	}
	line = strings.TrimSpace(line)
	line = strings.ReplaceAll(line, ",", ".")

	calificacion, err := strconv.ParseFloat(line, 64)
	if err != nil {
		info.Printf("%v Error al convertir calificación\n", err)
		return
	}

	fmt.Println("Calificación: ", calificacion)

	switch {
	case calificacion < 0 || calificacion > 100:
		bad.Println("Calificación No Válida")
	case calificacion < 60:
		bad.Printf("%s Reprobado\n", name)
	case calificacion <= 79:
		warn.Printf("%s Aprobado\n", name)
	case calificacion <= 79:
		warn.Printf("%s Aprobado\n", name)
	case calificacion > 80 && calificacion <= 89:
		ok.Printf("%s Notable\n", name)
	case calificacion > 90 && calificacion <= 100:
		ok.Printf("%s Excelente\n", name)
	}

}
