package main

import (
	"fmt"
	pck "go_21_Structs/src/mypackage"
)

func structPublicPrivate() {
	var myCar pck.CarPublic
	myCar.Brand = "Ferrari"
	fmt.Println("My Car", myCar)

	pck.PrintMessage()
}
