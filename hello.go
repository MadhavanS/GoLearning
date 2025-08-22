package main

import "fmt"

func main() {
	var name string = "Go"
	fmt.Printf("Hello %s!!!\n", name)
	number := 45
	fmt.Printf("%T\n", number)

	output := fmt.Sprintf("Hey %s ###", name)
	fmt.Println(output)
}
