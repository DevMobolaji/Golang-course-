package main

import "fmt"

func main() {
	score := 76

	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 75 {
		fmt.Println("Grade: B")
	} else if score >= 45 {
		fmt.Println("Grade: C")
	} else {
		fmt.Println("Grade: F")
	}

	//IF With short statement
	if age := 20; age >= 18 {
		fmt.Println("You are an adult.")
	} else {
		fmt.Println("You are a minor.")
	}

	items := 3
	pricePerItem := 20

	if total := items * pricePerItem; total > 100 {
		fmt.Println("Total cost is greater than 100.")
	} else {
		fmt.Println("Total cost is 100 or less.")
	}

}