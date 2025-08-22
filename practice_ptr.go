package main

import "fmt"

func main() {
	x := 10
	p := &x

	fmt.Println("x: ", x)
	fmt.Println("p (addr): ", p)
	fmt.Println("p (value at addr): ", *p)

	*p = 20
	fmt.Println("x after change via pointer: ", x)

}
