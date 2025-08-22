package main

import (
	"fmt"
)

func main() {
	ch := make(chan string)

	go func() {
		fmt.Println("Sending message...")
		ch <- "Hello from goroutine..." // blocks until main receives
		fmt.Println("Message sent ✅")
	}()

	// time.Sleep(3 * time.Second)
	msg := <-ch // receives blocks until goroutine sends
	fmt.Println("Received: ", msg)
}
