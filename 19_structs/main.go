package main 
import "fmt"

type user struct {
	name string
	age int
}

func main () {
	u1 := newUser("Alice", 30)
	fmt.Println(u1)


	//struct field are mutable by default
	u1.name = "Bob"
	u1.age = 25

	fmt.Println(u1)
}


func newUser(name string, age int) user {
	return user{name: name, age: age}
} 