package main

import (
	"testing"
)

func TestFullTimeEmployeeById(t *testing.T) {
	table := []struct {
		id               int
		dni              string
		mockFunc         func()
		expectedEmployee FullTimeEmployee
	}{
		{
			id: 1,
			dni: 1,
			mockFunc: func() {
				GetEmployeeById = func (id int) (Employee, error)  {
					return Employee{
						id: 1,
						Position: "CEO",
					}, nil
				}
				GetPersonById = func (id int) (Person, error) {
					return Person{
						DNI: "1",
						Name: "John Doe",
						Age: 41,
					}, nil
				}
			},
			expectedEmployee: FullTimeEmployee{
				Person: Person{
						DNI: "1",
						Name: "John Doe",
						Age: 41,
					},
				Employee: Employee{
						id: 1,
						Position: "CEO",
					}
			},
		},
	}
	originalGetEmployeeById := GetEmployeeById
	originalGetPersonByDni := GetPersonById
	for _, test := range table {
		test.mockFunc()
		ft, err := GetFullTimeEmployeeById(test.id, test.dni)
		if err != nil {
			t.Errorf("Error when getting Employee")
		}
	}
}
