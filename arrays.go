package main

import "fmt"

func main() {
	var arr [5]int
	j := 0
	for x := 1; x <= 10; x += 2 {
		arr[j] = x
		j++
	}
	fmt.Println(arr)

	arr2 := [5]int{1, 2, 3, 4, 5}
	fmt.Println(arr2)

	fmt.Println("SLICE:: ")
	var s []int = arr2[2:4]
	fmt.Println(s)
	fmt.Println(len(s)) // 3, 4
	fmt.Println(cap(s)) // 3, 4, 5

	s = append(s, 6)
	fmt.Println(s)

}
