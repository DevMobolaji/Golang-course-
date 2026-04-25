package main 
import "fmt"

func main() {

	//maps are a collection of key-value pairs where each key is unique and maps to a value. They are also known as dictionaries or hash tables in other programming languages.
	
	//maps are created using the make function or by using a map literal
	//map[keyValueType]valueType
	users := map[string]int{
		"alice": 25,
		"bob": 30,
	}

	fmt.Println(users["bob"])

	//make(map[keyType]valueType)

	info := make(map[string]string)

	info["name"] = "Golang Channel"
	info["language"] = "Go"
	fmt.Println(info["name"])

	 user := map[string]string {
		"name": "Alice",
		"email": "a@a.com",
	}
	delete(user, "email")
	fmt.Println(user)
}