package main

import "fmt"
func main() {
	//for range is a loop that iterates over a slice, array, map, or string

	views := []int{100, 200, 300, 400, 500}
	
	total := 0
	for i, v := range views {
		total += v
		fmt.Printf("Index: %d, Value: %d\n", i, v)
	}
	fmt.Printf("Total: %d\n", total)

}
