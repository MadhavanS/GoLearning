package main

import (
	"fmt"
	"sync"
	"time"
)

func printMessage(msg string, wg *sync.WaitGroup) {
	defer wg.Done() // ✅ mark this goroutine as finished when function ends

	for i := 0; i < 3; i++ {
		fmt.Println(msg, i)
		time.Sleep(200 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup

	wg.Add(1) // 👈 we expect 1 goroutine
	go printMessage("Goroutine call", &wg)

	go printMessage("Main call", &wg) // ❌ ERROR → forgot wg

	wg.Wait() // ✅ wait for all goroutines to finish
}
