package main

import "fmt"

func sumarTodo(numeros ...int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

func contarAtras(num int) {
	fmt.Println(num)
	if num == 1 {
		fmt.Println("Final CountDown")
		return
	}
	contarAtras(num - 1)
}

func main() {
	sumarTodo(4, 3, 2, 56, 47, 12)
	contarAtras(3)
	func(numeroNoIdentificado int) {
		if numeroNoIdentificado%2 == 0 {
			fmt.Println("El número es PAR")
		} else {
			fmt.Println("El número es IMPAR")
		}
	}(1233)

	// 1.	Declarar un slice de tipo float64 llamado calificaciones.
	calificaciones := make([]float64, 0)

	// 2.	Pedir al usuario ingresar tres calificaciones.
	var numero float64
	for i := 0; i < 3; i++ {
		fmt.Printf("Ingresa la calificación %d: \n", i+1)
		fmt.Scan(&numero)
		if numero < 0 || numero > 10 {
			fmt.Println("Calificación Incorrecta!")
			i--
		} else {

			// 3.	Usar append para agregar las calificaciones al slice.
			calificaciones = append(calificaciones, numero)
		}
	}

	// 4.	Recorrer el slice e imprime cada calificación.
	fmt.Println("Calificaciones")
	for i, calif := range calificaciones {
		fmt.Printf("Calificación %d: %.2f\n", i+1, calif)
	}

	// 5.	Calcular el promedio de las calificaciones y muéstralo en pantalla.
	var suma float64
	for _, calif := range calificaciones {
		suma += calif
	}
	promedio := suma / float64(len(calificaciones))

	fmt.Printf("Promedio: %.2f - ", promedio)

	// 6.	Si el promedio es mayor o igual a 6, muestra “Aprobado ”, si no, “Reprobado”.
	if promedio >= 6 {
		fmt.Println("Aprobado 🥳")
	} else {
		fmt.Println("Reprobado 🤦‍♂️")
	}

}
