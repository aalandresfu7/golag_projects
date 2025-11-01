package main

import "fmt"

func main2() {
	// cambiando el ejemplo anterior, citado
	// en la parte de abajo por uno con buffer
	c := make(chan int, 3)

	/* se pueden mostrar valores
	directamente desde el canal
	porque no necesita liberarlo
	dado que tiene una capacidad */
	c <- 1
	c <- 2
	// si me paso del número de mensajes > que el tamaño del buffer
	c <- 3
	c <- 4
	// sale el mismo error que para un canal sin buffer

	fmt.Println(<-c)
	fmt.Println(<-c)
	fmt.Println(<-c)
	fmt.Println(<-c)
}

/*
----
c := make(chan int)
c <- 1
fmt.Println(<-c)
---> Este código genera error porque
necesita una go Routine que reciba el valor enviado
al canal sin buffer:
ejemplo de eso:
func goFunction() {
<-c
}
El error sin una go Routine es:
fatal error: all goroutines are asleep - deadlock!
goroutine 1 [chan send]:
main.main()
        C:/Users/ageo.fuentes/golang/src/go_intermedio/concurrency/channels.go:8 +0x47
exit status 2

*/
