// Package main provides ...
package main

import "fmt"

type pc struct {
	brand string
	ram   int
	disk  int
}

func (myPc pc) ping() {
	fmt.Println(myPc.brand, "Pong")
}

func (myPc *pc) duplicateRAM() {
	myPc.ram = myPc.ram * 2
}

func punterosStructs() {
	a := 50
	b := &a
	fmt.Println("Variable a: ", a)
	fmt.Println("Dirección de memoria de la Variable a: ", b)
	fmt.Println("Valor de la dirección de memoria de la Variable a: ", *b)
	// Es decir que si yo modifico *b, a cambiaría de valor automáticamente porque
	// están apuntando a la misma dirección de memoria
	*b = 100
	fmt.Println("Cambio en el Valor de la dirección de memoria de la Variable a: ", *b)
	fmt.Println("Verificar si hay cambio de valor en la Variable a: ", a)

	myPc := pc{brand: "MSI", ram: 16, disk: 512}
	fmt.Println(myPc)
	myPc.ping()
	fmt.Println(myPc)
	myPc.duplicateRAM()
	fmt.Println(myPc)
	myPc.duplicateRAM()
	fmt.Println(myPc)

}
