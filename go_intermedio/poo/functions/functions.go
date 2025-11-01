package main

import (
	"fmt"
	"time"
)

// func double

func mainAnonimo() {
	// x := 5
	// y := func() int {
	// 	return x * 2
	// }()
	// fmt.Println(y)

	// No se debe hacer esto:
	// DRY Don't Repeat Yourself
	// Elimina cualquier duplicación
	// de información
	// z := 20
	// w := func() int {
	// 	return z * 2
	// }()
	// fmt.Println(w)

	c := make(chan int)
	go func() {
		fmt.Println("Starting Function")
		time.Sleep(5 * time.Second)
		fmt.Println("End")
		c <- 1
	}()
	<-c
}
