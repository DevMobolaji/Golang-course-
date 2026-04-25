package functions

func add (a, b int) int {
		return a + b
	}


func SumAndProduct(a, b int) (int, int) {
	sum := a + b
	product := a * b
	return sum, product
}

func main() {

	result := add(5, 10)
	println("Result:", result)	

}