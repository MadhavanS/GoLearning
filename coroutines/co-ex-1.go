package main

import (
	"fmt"
	"sync"
	"time"
)

func printer(msg string, times int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < times; i++ {
		fmt.Println(fmt.Sprintf("%s: Job %d done", msg, i+1))
		time.Sleep(2 * time.Second)
	}
}

func main() {
	var wg sync.WaitGroup

	threadCount := []int{3, 2, 5, 4, 12}

	for i, times := range threadCount {
		str := fmt.Sprintf("Worker %d", i+1)

		wg.Add(1)
		go printer(str, times, &wg)
	}
	// wg.Add(1)
	// printer("From main: ", 6, &wg)

	wg.Wait()
	fmt.Println("All goroutines finished ✅")
}
