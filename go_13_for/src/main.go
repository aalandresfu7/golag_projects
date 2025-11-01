package main

import (
	"fmt"
)

// mapas o diccionarios

func main() {
	m := make(map[string]int)
	m["Jose"] = 14
	m["Pepito"] = 12
	mapsConsola(m)
	recorridoMap(m)
	fmt.Println(getValueMap(m, "Jose"))
}

func getValueMap(m map[string]int, key string) (int, bool) {
	value, ok := m[key]
	return value, ok
}

func recorridoMap(m map[string]int) {
	for i, v := range m {
		fmt.Println(i, v)
	}
}

func mapsConsola(m map[string]int) {
	fmt.Println(m)
}
