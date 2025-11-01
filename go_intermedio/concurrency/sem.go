package main

// Buffered channels como semáforos

import (
	"fmt"
	"sync"
	"time"
)

/*
canal semáforo
c := [][][][][]
c := [goRoutine1][goRoutine2][goRoutine3][goRoutine4][goRoutine5]
c := [goRoutine1][goRoutine2][goRoutine6][goRoutine4][goRoutine5]
c := [][goRoutine2][goRoutine6][goRoutine4][goRoutine8]
c := [goRoutine7][][goRoutine6][goRoutine4][goRoutine8]
c := [goRoutine7][goRoutine9][goRoutine6][goRoutine10][goRoutine8]
c := [][][][][]
Si tenemos millones y millones de go routines para ejecutar
representa una utilidad de optimización del uso de recursos
al no ejecutar todas las goRoutines sino ejecutar las estipuladas
en el buffer del canal de forma simultanea.
*/

func mainSem() {
	c := make(chan int, 5)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		c <- 1
		wg.Add(1)
		go doSomething(i, &wg, c)
	}
	wg.Wait()
}

// emular procesos que demoran mucho tiempo
func doSomething(i int, wg *sync.WaitGroup, c chan int) {
	defer wg.Done()
	fmt.Printf("Id %d started\n", i)
	time.Sleep(2 * time.Second)
	fmt.Printf("Id %d finisched\n", i)
	<-c
}

/*
Consulte al respecto de un concepto que nuestro tutor ejemplifica en el minuto 8:42 aprox. y
se refiere a:
Una cola de trabajos (job queue) puede implementarse tanto con el modelo de concurrencia
integrado del lenguaje (gorutinas y canales) para casos sencillos,
// Job define el tipo de tarea a procesar
type Job func()

// Worker implementa la lógica de un trabajador
func Worker(id int, jobs &lt;-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		fmt.Printf("Worker %d: Iniciando trabajo...\n", id)
		j() // Ejecuta la tarea
		fmt.Printf("Worker %d: Trabajo finalizado.\n", id)
	}
}

// setupWorkers crea una cantidad de trabajadores
func setupWorkers(numWorkers int, jobs &lt;-chan Job, wg *sync.WaitGroup) {
	for i := 1; i &lt;= numWorkers; i++ {
		wg.Add(1)
		go Worker(i, jobs, wg)
	}
}

func main() {
	const numJobs = 10
	const numWorkers = 3

	// Crea un canal para los trabajos
	jobs := make(chan Job, numJobs)

	var wg sync.WaitGroup
	setupWorkers(numWorkers, jobs, &amp;wg)

	// Enviar trabajos al canal
	for i := 0; i &lt; numJobs; i++ {
		job := func(id int) Job {
			return func() {
				// Simula un trabajo
				time.Sleep(time.Duration(id) * 100 * time.Millisecond)
			}
		}(i)
		jobs &lt;- job
	}

	// Cierra el canal para indicar que no hay más trabajos
	close(jobs)

	// Espera a que todos los trabajadores terminen
	wg.Wait()

	fmt.Println("Todos los trabajos han sido procesados.")
}
como utilizando librerías externas para manejar necesidades más complejas como persistencia,
reintentos y escalabilidad. Se pueden usar brokers de mensajes como RabbitMQ o Redis, o sistemas de bases de datos como PostgreSQL, para construir soluciones robustas para procesar tareas en segundo plano.
Aquí un ejemplo sencillo con RabbitMQ:
import (
	"log"
	"github.com/streadway/amqp"
)

func main() {
	// Establecer conexión con RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Error al conectar con RabbitMQ: %v", err)
	}
	defer conn.Close()

	// Crear un canal
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Error al crear canal: %v", err)
	}
	defer ch.Close()

	// Declarar una cola
	q, err := ch.QueueDeclare(
		"tareas", // name
		false,    // durable
		false,    // delete when unused
		false,    // exclusive
		false,    // no-wait
		nil,      // arguments
	)
	if err != nil {
		log.Fatalf("Error al declarar la cola: %v", err)
	}

	// Publicar un mensaje (una tarea)
	err = ch.Publish(
		"",     // exchange
		q.Name, // routing key
		false,  // mandatory
		false,  // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte("Procesar datos de usuario X"),
		})
	if err != nil {
		log.Fatalf("Error al publicar mensaje: %v", err)
	}
	log.Printf("Mensaje enviado a la cola: %s", "Procesar datos de usuario X")
}

*/
