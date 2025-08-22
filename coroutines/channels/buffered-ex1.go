package main

import "fmt"

func main() {
	ch := make(chan int, 2) // buffer size 2

	ch <- 10
	fmt.Println("Sent 10")
	ch <- 20
	fmt.Println("Sent 20")

	// If we try to send another value without receiving, it blocks
	// ch <- 30 // would block because buffer is full

	fmt.Println("Received: ", <-ch)
	fmt.Println("Received: ", <-ch)
}
