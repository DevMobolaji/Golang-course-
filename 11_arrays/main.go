package main

import "fmt"

func main() {
	//fixed and cannot grow in size
	var marks [3]int

	marks[0] = 85
	marks[1] = 90
	marks[2] = 78

	//array literals
	res := [5]int{10, 20, 30, 40, 50}

	fmt.Println("Marks:", len(marks))
	fmt.Println("Result:", len(res))
}