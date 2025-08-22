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
		time.Sleep(300 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup

	// launch first goroutine
	wg.Add(1)
	go printMessage("Go-routine call1", 5, &wg)

	// launch second goroutine
	wg.Add(1)
	go printMessage("Go-routine call2", 8, &wg)

	// you could keep adding more goroutines like this
	// wg.Add(1)
	// go printMessage("Go-routine call3", 3, &wg)

	wg.Wait()
	fmt.Println("All goroutines finished ✅")
}
