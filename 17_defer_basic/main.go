package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("Case 1 success")

	if err := doSth(true); err != nil {
		fmt.Println("error", err)
	}

	fmt.Println("Case 2 failure")

	if err := doSth(false); err != nil {
		fmt.Println("error", err)
	}
}

func doSth (success bool) error {
	//resource related
	//start message => resources acquired
	//cleanup message => resource released

	//defer will guarantee this run at the end of the func 
	//it runs on both path whether success return or error return 
	defer fmt.Println("Clean up: resources released")

	if !success {
		return errors.New("Something went wrong, i am returning early")
	}

	fmt.Println("work: doing something imp")
	fmt.Println("work: this work is done")

	return nil

}