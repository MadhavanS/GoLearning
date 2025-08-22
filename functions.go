package main

import "fmt"

func main() {
	result := add(3, 6)
	fmt.Println(result)

	sum, sub := calc(12, 4)
	fmt.Println(sum, sub)

	mul, div := mulDiv(12, 4)
	fmt.Println(mul, div)
}

func add(a int, b int) int {
	// fmt.Println(a + b)
	return a + b
}

func calc(a, b int) (int, int) {
	return a + b, a - b
}

func mulDiv(a, b int) (mul int, div int) {
	defer fmt.Println("DEFER") // executes at the end of the function
	mul = a * b
	div = a / b
	fmt.Println("End Of Function")
	return
}
