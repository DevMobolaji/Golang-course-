package main

import "fmt"
func main() {
	points := map[string]int{
		"alice": 10,
		"bob": 100,
	}

	fmt.Println(points["bob"]) // Output: 0

	valB, ok := points["bob"]
	fmt.Println("Value:", valB, "OK:", ok) // Output: Value: 0 OK: true

	if valB, ok := points["bob"]; ok {
		fmt.Println("Value:", valB) // Output: Value: 0
	}

}
