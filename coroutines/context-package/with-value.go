package main

import (
	"context"
	"fmt"
	"time"
)

type ctxKey string

func worker(ctx context.Context) {
	reqID := ctx.Value(ctxKey("requestID"))

	for i := 0; i < 3; i++ {
		fmt.Printf("Worker handling request %v (step %d)\n", reqID, i+1)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	ctx := context.Background()

	ctx = context.WithValue(ctx, ctxKey("requestID"), "REQ-12345")

	go worker(ctx)

	time.Sleep(2 * time.Second)
	fmt.Println("Main finished.")
}
