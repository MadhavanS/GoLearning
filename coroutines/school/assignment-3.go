package main

import "fmt"

func student(ch chan string, ack chan bool, stud string) {
	msg := fmt.Sprintf("Student %s", stud)
	ch <- msg
	fmt.Println("Assignment sent ✅")
	ack <- true // tell teacher "I’m done"
}

func main() {
	students := []string{"Felix", "Sarah", "Sasha", "William", "Carl"}
	ch := make(chan string)
	ack := make(chan bool)

	for _, stud := range students {
		go student(ch, ack, stud)
	}

	for range students {
		msg := <-ch
		<-ack // wait for "Assignment sent ✅" to finish
		fmt.Println("Teacher receiving:", msg)
	}
}
