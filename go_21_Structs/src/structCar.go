// Package main provides ...
package main

import "fmt"

type car struct {
	brand            string   // Ford, Renault, Toyota
	model            string   // Mustang, Logan, Corolla
	year             int      // 2024, 98, 2001
	color            string   // Blanco, Negro, Gris, Plata
	vin              string   // 1G1GC12A301234567
	mileage          float64  // 0.0 km, 1000.00 km
	engineType       string   // gasolina, diésel, eléctricos e híbridos
	numberOfDoors    int      // 2, 3, 4 o 5 puertas
	fuelLevel        float64  // 0.0, 0.5, 0.75, 0.625 de la capacidad total
	isElectric       bool     // de Motor eléctrico o de Gasolina
	isRunning        bool     // Está encendido, se agrega una característica más de comportamiento
	horsePower       int      // 100, 140, 840, 1200 CV
	transmissionType string   // Manual, Automática, Continuamente Variable (CVT), Doble Embrague (DCT)
	bodyType         string   // Sedan, SUV, Coupe, Hatchback, Convertible, Minivan, Pickup, Comerciales
	fuelType         string   // Gasolina, Diesel, Electrico, Hibrido
	seatingCapacity  int      // Capacidad segura de pasajeros 5, 7, 15
	driveTrain       string   // FWD, RWD, AWD, 4x4(4WD)
	features         []string // Sunroof (Techo Corredizo), LeatherSeats (Asientos de Piel), NavigationSystem (Sistema de navegación), BackupCamera (Cámara de Reversa)
	isSportsCar      bool     // Es un carro deportivo? Con características de alto rendimiento
	maximumSpeed     float64  // 180 - 220 - 300 - 500 km/h

}

func structCar() {
	myCar := car{brand: "Ford", year: 2020}
	fmt.Println(myCar)

	//Otra manera
	var otherCar car
	otherCar.brand = "Ferrari"
	otherCar.model = "SF90 Stradale"
	otherCar.year = 2026
	otherCar.color = "Rojo"
	otherCar.vin = "ZFF65LJA5A0819156"
	otherCar.mileage = 0.0
	otherCar.engineType = "Híbrido"
	otherCar.numberOfDoors = 2
	otherCar.fuelLevel = 0.0
	otherCar.isElectric = true
	otherCar.isRunning = true
	otherCar.horsePower = 1000
	otherCar.transmissionType = "Automática"
	otherCar.bodyType = "Convertible"
	otherCar.fuelType = "Híbrido"
	otherCar.seatingCapacity = 2
	otherCar.driveTrain = "AWD"
	featuresFerrari := []string{"Sunroof", "LeatherSeats", "NavigationSystem", "BackupCamera"}
	otherCar.features = append(otherCar.features, featuresFerrari...)
	otherCar.isSportsCar = true
	otherCar.maximumSpeed = 330.0
	fmt.Println(otherCar)
}
