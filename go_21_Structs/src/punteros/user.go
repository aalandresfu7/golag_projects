// Package punteros provides ...
package punteros

type User struct {
	id       int
	name     string
	age      int
	userType string
}

func NewUser(id int, name string, age int, userType string) *User {
	return &User{id: id, name: name, age: age, userType: userType}
}

/* func (userAux *User) User(id int, name string, age int, userType string) {
	userAux.id = id
	userAux.name = name
	userAux.age = age
	userAux.userType = userType
	//userAux = User{id: id, name: name, age: age, userType: userType} imposible
} */

func (userAux *User) SetId(id int) {
	userAux.id = id
}

func (userAux User) GetId() int {
	return userAux.id
}

func (userAux *User) SetName(name string) {
	userAux.name = name
}

func (userAux User) GetName() string {
	return userAux.name
}

func (userAux *User) SetAge(age int) {
	userAux.age = age
}

func (userAux User) GetAge() int {
	return userAux.age
}

func (userAux *User) SetUserType(userType string) {
	userAux.userType = userType
}

func (userAux User) GetUserType() string {
	return userAux.userType
}
