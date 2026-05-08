package main 

import (
	"fmt"
	"strconv"
	"log"
)

func main() {
	//go does not have exceptions, it uses multiple return values to handle errors
	//the convention is to return a value and an error, where the error is nil if there is no error

	//val, err := someFunction()
	//if err != nil {
	//	//handle error
	//} else {
	//	//use val
	//}

	//this allows for more explicit error handling and avoids the pitfalls of exceptions, such as unhandled exceptions and stack traces

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
		input := "30"

		level, err := parseLevel(input)

		if err != nil {
			return err
		}
		fmt.Println("Selected level", level)
		return nil
}

func parseLevel(s string) (int, error) {
	// (value, error)
	// nil error means no error, 
	// non-nil error means there was an error

	//pattern: func parseLevel(s string) (int, error) {
	//	//try to parse s as an int
	//	if parsing fails {
	//		return 0, fmt.Errorf("invalid level: %s", s)
	//	}
	//	return parsedValue, nil
	//}
	n, error := strconv.Atoi(s)

	if error != nil {
		return 0, fmt.Errorf("invalid level: %s", s)
	}

	if n < 1 || n > 5 {
		return 0, fmt.Errorf("level must be between 1 and 5: %d", n)
	}

	return n, nil
}
