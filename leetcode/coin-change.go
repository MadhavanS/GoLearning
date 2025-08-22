package main

import (
	"fmt"
	"slices"
)

func main() {
	inp := []int{2, 1, 5}
	slices.Sort(inp)
	bottomUp(inp, 11)
}

func bottomUp(coins []int, amt int) int {
	arr := make([]int, amt+1)
	arr[0] = 0

	for i := 1; i <= amt; i++ {
		for j := 0; j < len(coins); j++ {
			if coins[j] >= i {
				arr[i] = (1 + arr[coins[j]-i])
			}
		}
	}
	fmt.Println(arr)
	return -1
}
