package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"proyecto_api_alberto/storage"
)

type NombresHabler struct {
	st storage.Storage
}

func NewNombresHandler(st storage.Storage) *NombresHabler {
	return &NombresHabler{st: st}
}

func (h *NombresHabler) GetNombres(w http.ResponseWriter, r *http.Request) {
	nombres := h.st.GetAll()
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(nombres) // encia la respuesta Json
}

func (h *NombresHabler) AddNombre(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Nombre string `json:"nombre"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	h.st.Add(data.Nombre)

	w.WriteHeader(http.StatusCreated)
	fmt.Println("Nombre agregado correctamente", data.Nombre)
}
