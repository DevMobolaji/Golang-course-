package main 

import "fmt"

func add (a, b int) int {
	return a + b
}

//multiple return values
func sumAndProduct (a, b int) (int, int) {
	return a + b, a * b
}

//named return values
func sumAndProductNamed (a, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return
}

//error handling with multiple return values
func divide (a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}


//variadic function
func sumAll (numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

//anonymous function assigned to a variable
var multiply = func(n int) int {
	return n * n
}


func main () {
	sum := add(5,9)
	fmt.Println("Sum:", sum)

	s, p := sumAndProduct(5, 9)	
	fmt.Printf("Sum: %d, Product: %d\n", s, p)


	//ignoring sum with blank identifier
	_, product := sumAndProduct(5, 9)
	fmt.Printf("Product: %d\n", product)

	//using named return values
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
	value := []int{1,2,3,4,5}

	 
	//variadic function with multiple arguments
	total := sumAll(1, 2, 3, 4, 5)
	fmt.Println("Total:", total)

	//passing slice to variadic function
	totalsFromSlice := sumAll(value...)
	fmt.Println("Total from slice:", totalsFromSlice)

	//using anonymous function
	fmt.Println("Multiply 5:", multiply(5))

	res1 := func(a, b int) int {
		return a + b
	}(3, 4)
	fmt.Println("Result of anonymous function:", res1)
}