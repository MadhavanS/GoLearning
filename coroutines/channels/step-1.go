package main

import (
	"fmt"
	"time"
)

func worker(id int, ch chan string) {
	for i := 1; i <= 3; i++ {
		msg := fmt.Sprintf("Worker %d finished job %d", id, i)
		ch <- msg // send msg into channel
		time.Sleep(2 * time.Second)
	}
}

func main() {
	ch := make(chan string)

	// start 2 workers
	go worker(1, ch)
	go worker(2, ch)

	// receive 6 messages (3 for each worker)
	for i := 0; i < 6; i++ {
		fmt.Println(<-ch) // receive from channel
	}
}
