package main

import "fmt"

func main() {
	fruits :=[]string{"apple", "banana", "cherry"}

	fmt.Println("Fruits:", fruits)

	//slices literals
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("Numbers:", numbers)

	//slices with make function
	slice := make([]int, 5)
	fmt.Println("Slice with make:", slice)

	slice[0] = 10
	slice[1] = 20
	slice[2] = 30
	slice[3] = 40
	slice[4] = 50

	fmt.Println("Updated Slice:", slice)

	slice = append(slice, 60)
	fmt.Println("Slice after append:", slice)

	todos := []string{"Buy groceries", "Clean the house", "Pay bills"}
	fmt.Println("Todos:", todos)

	more := []string{"Go for a walk", "Read a book"}
	todos = append(todos, more...)
	fmt.Println("Updated Todos:", todos)
}