package main 
import "fmt"


func main() {
	//Pointer is a variable that holds the memory address of another variable or any value.

	//&x -> gives the memory address of x (makes a pointer to x)
	//*x -> gives the value stored at the memory address x (dereference x) and you can read or modify the value at that address

	//pointers are useful for:
	//1. modifying the value of a variable from another function
	//2. passing large structs or arrays without copying them
	//3. implementing data structures like linked lists and trees

	score := 10
	fmt.Println("score before bonus", score)

	addBonus(&score)

	fmt.Println("score after bonus", score)
}


func addBonus(score *int) {
	*score += 5
}