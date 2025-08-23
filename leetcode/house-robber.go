package main

import "fmt"

func rob(nums []int) int {
	robber1, robber2, high := 0, 0, 0

	for _, num := range nums {
		fmt.Println(num)
		high = max(num+robber1, high)
		robber1, robber2 = robber2, high
	}

	return high
}

func main() {
	inp := []int{7, 2, 9, 3, 1}
	fmt.Println(rob(inp))
}
