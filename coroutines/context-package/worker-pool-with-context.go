package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func worker(ctx context.Context, id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			// stop work when context is cancelled
			fmt.Printf("Worker %d stopped: %v\n", id, ctx.Err())
			return
		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Worker %d finished (no more jobs)\n", id)
				return
			}
			// simulate work
			time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
			fmt.Printf("Worker %d processed job %d\n", id, job)
			results <- job * 2
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	jobs := make(chan int, 10)
	results := make(chan int, 10)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	// start 3 workers
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go worker(ctx, w, jobs, results, &wg)
	}

	// send 10 jobs
	for j := 1; j <= 10; j++ {
		jobs <- j
	}
	close(jobs)

	// wait for workers
	go func() {
		wg.Wait()
		close(results)
	}()

	// read results until workers stop
	for r := range results {
		fmt.Println("Result:", r)
	}

	fmt.Println("All work done ✅")
}
