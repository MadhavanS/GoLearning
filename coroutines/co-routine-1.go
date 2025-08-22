package main

import (
	"fmt"
	"time"
)

func main() {
	go PrintMessage("Hello from Goroutine", 10)
	PrintMessage("Hello from main()", 5)
}

func PrintMessage(msg string, times int) {
	for i := 1; i <= times; i++ {
		fmt.Println(msg, i)
		time.Sleep(500 * time.Millisecond)
	}
}
