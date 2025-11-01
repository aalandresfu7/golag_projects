package main

import "fmt"

func say(text string, c chan<- string) {
	c <- text
}

func channelConcurrenciaEficiente() {
	// a make hay que indicarle la cantidad de datos por
	// buena practica make(chan string, 1)
	c := make(chan string, 1)

	fmt.Println("Hello")

	go say("Bye", c)
	fmt.Println(<-c)
}
