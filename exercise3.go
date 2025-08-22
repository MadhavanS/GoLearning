package main

import (
	"fmt"
)

func main() {
	sum := 0
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Printf("For loop Sum: %d\n", sum)

	j := 1
	sum = 0
	for j <= 100 {
		sum += j
		j++
	}
	fmt.Printf("While style loop Sum: %d", sum)
}
