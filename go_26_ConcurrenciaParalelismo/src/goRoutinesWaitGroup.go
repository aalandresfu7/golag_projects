// Package main provides ...
package main

import (
	"fmt"
	"sync"
	"time"
)

// Se debe modificar con WaitGroup
func sayGoRoutines(text string, wg *sync.WaitGroup) {
	// wg esperará que se ejecute esta goRoutine
	// para finalizar la ejecución
	defer wg.Done()
	fmt.Println(text)
}

func goRoutinesWaitGroup() {
	// WaitGRoup es un acumulador de goRoutines
	var wg sync.WaitGroup

	fmt.Println("Hello")
	// adicionamos una goRoutine
	wg.Add(1)

	// Go permite ejecutar instrucciones de forma
	// concurrente
	go sayGoRoutines("World", &wg)

	// espera hasta que se ejecute la última goRoutine
	wg.Wait()

	// POdría ser con time sleep pero usaremos
	// sync WaitGroup que acumula goRoutines para
	// luego liberarlas poco a poco
	// time.Sleep(time.Second * 1)

	// concurrencia en funciones anónimas
	go func(text string) {
		fmt.Println(text)
	}("Adiós")
	time.Sleep(time.Second * 1)
}
