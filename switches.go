package main

import "fmt"

func main() {
	ans := 100

	/*
		switch ans {
		case 1, 10:
			fmt.Println("1")
		case 2:
			fmt.Println("2")
		default:
			fmt.Println("Default")
		}
	*/

	switch {
	case (ans % 2) == 0:
		fmt.Println("1")
	case (ans % 2) == 1:
		fmt.Println("0")
	default:
		fmt.Println("100")
	}
}
