package main 

import "fmt"
func main() {	
	//map[keyType]valueType
	age := map[string]int{
		"Alice": 30,
		"Bob": 25,
	}

	fmt.Println("Ages:", age)
	age["Charlie"] = 35
	fmt.Println("Updated Ages:", age)

	//make([string]int)
	ages := make(map[string]int)

	fmt.Println("Ages:", ages)
 
	ages["Dave"] = 40
	fmt.Println("Ages after adding Dave:", ages)

	//delete(map, key)
	delete(ages, "Dave")
	fmt.Println("Ages after deleting Dave:", ages)


	//check if key exists
	if val, ok := age["Alice"]; ok {
		fmt.Printf("Alice's age is %d\n", val)
	} else {
		fmt.Println("Alice not found")
	}

	if val, ok := age["Eve"]; ok {
		fmt.Printf("Eve's age is %d\n", val)
	} else {
		fmt.Println("Eve not found")
	}

	//iterating over map
	for name, age := range age {
		fmt.Printf("%s is %d years old\n", name, age)
	}
	 
}