// Package main provides ...
package main

import "fmt"

func message(text string, c chan string) {
	c <- text
}

func main() {
	c := make(chan string, 2)
	c <- "mensaje1"
	c <- "mensaje2"

	fmt.Println(len(c), cap(c))

	// Range y Close
	close(c)

	// c <- "mensaje3"
	for message := range c {
		fmt.Println(message)
	}

	// Select
	email := make(chan string)
	email2 := make(chan string)
	go message("Mensaje1", email)
	go message("Mensaje2", email2)
	for i := 0; i < 2; i++ {
		select {
		case m1 := <-email:
			fmt.Println("Mensaje recibido de email", m1)
		case m2 := <-email2:
			fmt.Println("Mensaje recibido de email2", m2)

		}

	}
}
