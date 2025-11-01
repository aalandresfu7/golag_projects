package main

import "testing"

/*
commands TESTING
go test -cover
go test -coverprofile=coverage
go tool cover -func=coverage
go tool cover -html=coverage
commands PROFILING
go test -cpuprofile=cpu
go tool pprof cpu
--dentro de pprof
list Fibonacci
*/

func TestSum(t *testing.T) {
	// total := Sum(5, 5)
	// if total != 11 {
	// 	t.Errorf("Sum was incorrect, got %d expected %d", total, 11)
	// }
	tables := []struct {
		a int
		b int
		n int
	}{
		{1, 2, 3},
		{2, 2, 4},
		{25, 26, 51},
	}

	for _, item := range tables {
		total := Sum(item.a, item.b)
		if total != item.n {
			t.Errorf("Sum was incorrect, got %d expected %d", total, item.n)
		}
	}
}

func TestGetMax(t *testing.T) {
	tables := []struct {
		a int
		b int
		n int
	}{
		{3, 2, 3},
		{4, 2, 4},
		{28, 29, 29},
	}

	for _, item := range tables {
		total := GetMax(item.a, item.b)
		if total != item.n {
			t.Errorf("Sum was incorrect, got %d expected %d", total, item.n)
		}
	}
}

func TestFibonacci(t *testing.T) {
	tables := []struct {
		a int64
		n int64
	}{
		{1, 1},
		{8, 21},
		{50, 12586269025},
	}

	for _, item := range tables {
		total := Fibonacci(item.a)
		if total != item.n {
			t.Errorf("Sum was incorrect, got %d expected %d", total, item.n)
		}
	}
}
