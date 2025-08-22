package main

import "fmt"

func main() {
	fmt.Printf("%d", climbingStairs(5))
}

func climbingStairs(n int) int {
	first, second := 1, 1

	i := 1
	for i <= (n - 1) {
		first, second = first+second, first
		i++
	}

	return first
}
