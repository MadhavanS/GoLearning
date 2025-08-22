package main

import "fmt"

func main() {
	x := 5
	y := &x
	fmt.Println(x, y)

	*y = 10
	fmt.Println(x, y)

	name := "Maddy"
	fmt.Println("Name ", name)
	modify(&name)
	fmt.Println("Modified Name ", name)
	unModify(name)
	fmt.Println("UnModify Name ", name)
}

func modify(name *string) {
	*name = "Madhavan!"
}

func unModify(name string) {
	name = "hehe"
}
