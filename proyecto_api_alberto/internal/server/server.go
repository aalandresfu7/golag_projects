package server

import (
	"proyecto_api_alberto/internal/handlers"
	"proyecto_api_alberto/storage"

	"github.com/gorilla/mux"
)

type Server struct {
	Router  *mux.Router
	Storage storage.Storage
}

func New() *Server {
	st := storage.NewFileStorage("nombres.txt")
	h := handlers.NewNombresHandler(st)

	r := *mux.NewRouter()
	r.HandleFunc("/nombres", h.GetNombres).Methods("GET")
	r.HandleFunc("/nombres", h.AddNombre).Methods("POST")

	return &Server{Router: &r, Storage: st}
}
