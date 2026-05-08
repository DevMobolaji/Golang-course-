package main  

import "fmt"

type User struct {
	Name string
	Age int
}

func main () {
	//method with pointer receiver means the method receives a pointer to the struct
	//this allows the method to modify the struct's fields and have those changes reflected outside the method

	//pointer receiver is useful when you want to modify the struct or when the struct is large and you want to avoid copying it

	//value receiver is useful when you don't need to modify the struct and when the struct is small, as it can be more efficient than using a pointer

	//in general, if your method needs to modify the struct or if the struct is large, use a pointer receiver. Otherwise, use a value receiver.

	u1 := User {
		Name: "Alice",
		Age: 30,
	}
	fmt.Println("Age Before:", u1.Age)

	u1.Birthday()
	fmt.Println("Age After:", u1.Age)
}

func(u *User) Birthday() {
	u.Age++
}