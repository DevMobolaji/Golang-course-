package main

import (
	"fmt"
	"go-module/internal/greet"
)

func main() {
	msg1 := greet.Greet("Alice")

	fmt.Println(msg1)
}
