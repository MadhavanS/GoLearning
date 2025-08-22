package main

import "fmt"

func main() {
	num := 5
	fmt.Println("Before increment: ", num)

	increment(&num)

	fmt.Println("After increment: ", num)
}

func increment(temp *int) {
	*temp = *temp + 1
}
