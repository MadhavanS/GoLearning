package main

import "fmt"

func main() {
	a, b := 10, 20
	fmt.Println("Before swap:", a, b)

	swap(&a, &b)

	fmt.Println("After swap:", a, b) // should print: 20 10
}

func swap(aPtr, bPtr *int) {
	*aPtr, *bPtr = *bPtr, *aPtr
}
