// Package main provides ...
package main

import "fmt"

type pcNovo struct {
	ram   int
	brand string
	disk  int
}

func (myPc pcNovo) String() string {
	return fmt.Sprintf("Tengo %d GB RAM, %d GB Disco y es una %s", myPc.ram, myPc.disk, myPc.brand)
}

func personalizarOutputsStringers() {
	myPc := pcNovo{ram: 16, brand: "msi", disk: 256}
	fmt.Println(myPc)
}
