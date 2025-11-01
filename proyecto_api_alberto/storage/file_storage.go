package storage

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

type Storage interface {
	Add(nombre string)
	GetAll() []string
}

type FileStorage struct {
	mu       sync.Mutex
	filepath string
	nombres  []string
}

func NewFileStorage(filepath string) *FileStorage {
	fs := &FileStorage{filepath: filepath}
	fs.loadFromFile()
	return fs
}

func (fs *FileStorage) Add(nombre string) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.nombres = append(fs.nombres, nombre)
	fs.saveToFile(nombre)
}

func (fs *FileStorage) GetAll() []string {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	return append([]string(nil), fs.nombres...)
}

func (fs *FileStorage) saveToFile(nombre string) {
	f, err := os.OpenFile(fs.filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error al abrir el archivo: ", err)
	}

	defer f.Close()

	if _, err := f.WriteString(nombre + "\n"); err != nil {
		fmt.Println("Error escribiendo el archivo: ", err)
	}
}

func (fs *FileStorage) loadFromFile() {
	data, err := os.ReadFile(fs.filepath)
	if err != nil {
		return
	}

	lineas := strings.Split(string(data), "\n")
	for _, l := range lineas {
		if l != "" {
			fs.nombres = append(fs.nombres, l)
		}
	}
}
