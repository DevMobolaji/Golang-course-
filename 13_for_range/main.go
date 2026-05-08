package main 

import "fmt"

func main () {
	views := []int{100, 200, 300, 400, 500}


	total := 0
	for i, v := range views {
		fmt.Printf("Index: %d, Value: %d\n", i, v)
		total += v
	}
	fmt.Printf("Total: %d\n", total)

	for _, v := range views {
		fmt.Printf("Value: %d\n", v)
	}

	for i := range views {
		fmt.Printf("Index: %d\n", i)
	}
}