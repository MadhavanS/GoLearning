package main

import (
	"fmt"
)

func main() {
	x := closures
	x()

	y := func() {
		fmt.Println("Hey There!!")
	}
	y()

	z := func(arg1 int) int {
		return arg1 * -1
	}(3)

	fmt.Println(z)

	w := func(arg1 string) string {
		return "Hello, " + arg1
	}
	wishHim(w)

	returnFunc("Hahaha!!!")()
}

func returnFunc(arg string) func() {
	return func() { fmt.Println("Are you smiling?? ", arg) }
}

func wishHim(myFunc func(arg string) string) {
	fmt.Println(myFunc("Welcome to Closures!"))
}

func closures() {
	fmt.Println("Hello Closure!")
}
