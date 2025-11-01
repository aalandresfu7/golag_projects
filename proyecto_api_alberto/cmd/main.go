package main

import (
	"fmt"
	"log"
	"net/http"
	"proyecto_api_alberto/internal/server"
)

func main() {
	srv := server.New()
	fmt.Println("Iniciando Servidor localhost")
	log.Fatal(http.ListenAndServe(":8080", srv.Router))
}
