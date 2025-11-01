package main

import (
	"fmt"
	"go_21_Structs/src/punteros"
)

func retoPunterosPrivPublic() {
	var user punteros.User
	user.SetId(1)
	user.SetName("Ageo Fuentes")
	user.SetAge(41)
	user.SetUserType("SuperUsuario")
	fmt.Println("Mi usuario struct público y atributos privados: ", user)
	fmt.Println(user.GetAge())

	//userAux := punteros.User.NewUser{2, "TEST", 32, "Root"}

}
