package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// create a cancellable context
	ctx, cancel := context.WithCancel(context.Background())

	go worker(ctx, 1)
	go worker(ctx, 2)

	time.Sleep(3 * time.Second)
	fmt.Println("Main: canceling workers")
	cancel() // cancel all workers

	time.Sleep(1 * time.Second)
	fmt.Println("Main finished")
}

func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker ", id, " stopping: ", ctx.Err())
			return
		default:
			fmt.Println("Worker ", id, " is working....")
			time.Sleep(500 * time.Millisecond)
		}
	}
}
