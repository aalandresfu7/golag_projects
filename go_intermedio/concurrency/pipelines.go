package main

import "fmt"

/*
Tipos de uso a los canales en GO
Escrititura:
(c chan<- int)
Lectura:
(c <-chan int)
*/

func Generator(c chan<- int) {
	for i := 0; i < 11; i++ {
		c <- i
	}
	close(c)
}

func Double(in <-chan int, out chan<- int) {
	for value := range in {
		out <- 2 * value
		/*La siguiente instrucción genera error porque*/
		// in <- 1
		/*Porque la función actual es la que lee
		el canal sin buffer entonces y no se puede
		enviar valores a un canal sin buffer porque
		se bloquea para recibir data hasta que lo liberan */
	}
	close(out)
}

func Print(c <-chan int) {
	for value := range c {
		fmt.Println(value)
	}
}

func mainPipelines() {
	generator := make(chan int)
	doubles := make(chan int)
	go Generator(generator)
	go Double(generator, doubles)
	Print(doubles)
}
