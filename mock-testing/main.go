package main

import "time"

type Person struct {
	DNI  string
	Name string
	Age  string
}

type Employee struct {
	Id       int
	Position string
}

type FullTimeEmployee struct {
	Employee
	Person
}

// Formr

var GetPersonById = func(dni string) (Person, error) {
	time.Sleep(1 * time.Second)
	// SELECT * FROM Persona WHERE DNI =
	return Person{}, nil
}

func GetEmployeeById(id int) (Employee, error) {
	time.Sleep(1 * time.Second)
	// SELECT * FROM Persona WHERE DNI =
	return Employee{}, nil
}

func GetFullTimeEmployeeById(id int, dni string) (FullTimeEmployee, error) {
	var ftEmployee FullTimeEmployee
	e, err := GetEmployeeById(id)
	if err != nil {
		return ftEmployee, err
	}
	ftEmployee.Employee = e
	p, err := GetPersonById(dni)
	if err != nil {
		return ftEmployee, err
	}
	ftEmployee.Person = p
	return ftEmployee, nil
}

// func main() {
// 	var ftEmployee FullTimeEmployee
// }
