package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	go worker(ctx, 1)
	go worker(ctx, 2)

	time.Sleep(5 * time.Second)
	fmt.Println("Main finished.")
}

func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker ", id, " stopping: ", ctx.Err())
			return
		default:
			fmt.Println("Worker ", id, " is working....")
			time.Sleep(800 * time.Millisecond)
		}
	}
}
