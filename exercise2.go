package main

import "fmt"

func main() {
	var name string = "James"
	age := 30
	var isMember bool = false

	fmt.Printf("%s is %d years old, also membership status is %t.\n", name, age, isMember)
	age++
	fmt.Printf("%s age is %d increased by 1", name, age)
}
