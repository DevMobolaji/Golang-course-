package main
import "fmt"

func main() {
	//length is how many elements are currently in the slice
	//capacity is how many elements the slice can hold before it needs to be resized

	//if we are exceeding the capacity of the slice, it will create a new slice with double the capacity and copy the old elements to the new slice - it grows dynamically

	//make([]T, length, capacity)
	scores := make([]int, 0,5)

	scores = append(scores, 10)
	scores = append(scores, 20)
	scores = append(scores, 30)
	scores = append(scores, 40)
	scores = append(scores, 50)
	scores = append(scores, 60)

	fmt.Printf("Length: %d, Capacity: %d\n", len(scores), cap(scores))
	fmt.Print(scores, len(scores), cap(scores))

	todos := []string{"Buy groceries", "Clean the house", "Pay bills"}
	more := []string{"Go for a walk", "Read a book"}

	//... is used to append all elements of one slice to another
	todos = append(todos, more...)
	fmt.Println(todos)
}