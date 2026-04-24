package main 

//Import brings in external packages that we can use in our code. 
// and we can import multiple packages at once using parentheses.
import (
	"fmt",
	"math"
)

func main() {
	//packageName.FunctionName() to use a function from an imported package.
	
	fmt.Println("Hello, World!")
	fmt.Println("Square root of 16:", math.Sqrt(16))
}