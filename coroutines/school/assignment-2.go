package main

import (
	"fmt"
	"sync"
	"time"
)

func teacher(ch chan string, stud string, wg *sync.WaitGroup) {
	defer wg.Done()
	msg := fmt.Sprintf("Student %s", stud)
	ch <- msg
	fmt.Println("Assignment sent ✅")
}

func main() {
	students := []string{"Felix", "Sarah", "Sasha", "William", "Carl"}
	ch := make(chan string)
	var wg sync.WaitGroup

	for _, stud := range students {
		wg.Add(1)
		go teacher(ch, stud, &wg)
	}

	for range students {
		time.Sleep(1 * time.Second) // give student time to print
		fmt.Println("Teacher received: ", <-ch)
	}

	wg.Wait()
}
