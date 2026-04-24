package main

import "fmt"

func main() {
	const Pi = 3.14 //Pi is a constant and cannot be changed
	const appName = "Go Basics"

	//type constants 
	const maxUsers int = 100
	const maxRating float64 = 5.0

	fmt.Println("Pi:", Pi)
	fmt.Println("App Name:", appName)
	fmt.Println("Max Users:", maxUsers)
	fmt.Println("Max Rating:", maxRating)
}