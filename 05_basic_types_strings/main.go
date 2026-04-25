package main

import (
	"fmt";
	"strings"
)
func main() {

	firstname := "John"
	lastname := "Doe"
	
	fullname := firstname + " " + lastname
	fmt.Println("Full Name:", fullname)

	fmt.Println(strings.ToUpper(fullname)) // Convert to uppercase
	fmt.Println(strings.ToLower(fullname)) // Convert to lowercase

	fmt.Println("Length of Full Name:", len(fullname)) // Get length of the string
}