package main


import "fmt"
func main() {
	fmt.Println("Hello, World!")

	for i := 0; i <= 5; i++ {
		fmt.Println("Iteration:", i)
	}

	N := 10; 
	sum := 0

	for i := 1; i <= N; i++ {
		sum  += i
	}

	fmt.Printf("The sum of the first %d natural numbers is: %d\n", N, sum)


	days := 8

	switch days {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Invalid day")
	}
}