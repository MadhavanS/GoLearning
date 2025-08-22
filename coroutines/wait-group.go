package main

import (
	"fmt"
	"sync"
	"time"
)

func printMessage(msg string, times int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 1; i <= times; i++ {
		fmt.Println(msg, i)
		time.Sleep(400 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup

	wg.Add(2)
	go printMessage("Go-routine call1 ", 5, &wg)
	go printMessage("Go-routine call2 ", 8, &wg)

	wg.Wait()

	fmt.Println("All goroutines finished ✅")
}
