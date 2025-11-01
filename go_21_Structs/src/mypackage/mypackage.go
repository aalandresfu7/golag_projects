package mypackage

import "fmt"

// CarPublic es una Car con acceso público
type CarPublic struct {
	Brand string // Ford, Renault, Toyota
	Model string // Mustang, Logan, Corolla
	Year  int    // 2024, 98, 2001
}

type carPrivate struct {
	brand string // Ford, Renault, Toyota
	model string // Mustang, Logan, Corolla
	year  int    // 2024, 98, 2001
}

// Función Pública
func PrintMessage() {
	var myOtherCar carPrivate
	myOtherCar.brand = "Renault"
	myOtherCar.model = "Logan"
	myOtherCar.year = 2027
	fmt.Println("Imprimiendo un Car Private: ", myOtherCar)
	printMessage()
}

// Función privada
func printMessage() {
	var myOtherCar carPrivate
	myOtherCar.brand = "Ford"
	myOtherCar.model = "Mustang"
	myOtherCar.year = 2016
	fmt.Println("Imprimiendo un Car Private: ", myOtherCar)
}
