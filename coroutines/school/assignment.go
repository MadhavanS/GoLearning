package main

import (
	"fmt"
	"time"
)

func main() {
	students := []string{"Felix", "Sarah", "Sasha", "William", "Carl"}

	// buffered channel
	ch := make(chan string, len(students))

	for _, stud := range students {
		go func(name string) {
			msg := fmt.Sprintf("Student %s", stud)
			ch <- msg
			fmt.Println("Assignment sent")
		}(stud)
	}

	for range students {
		fmt.Println("Teacher received:", <-ch)
		time.Sleep(1 * time.Second) // teacher is "checking" slowly
	}

	// un-buffered channel
	ch2 := make(chan string)
	for i := range students {
		go teacher(ch2, students[i])
	}

	for range students {
		fmt.Println("Teacher receiving: ", <-ch2)
		time.Sleep(1 * time.Second)
	}

}

func teacher(ch2 chan string, stud string) {
	msg := fmt.Sprintf("Student %s", stud)
	ch2 <- msg
	fmt.Println("Assigment sent ✅")
}
