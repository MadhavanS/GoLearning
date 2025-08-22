package main

import "fmt"

type Student struct {
	Name  string
	Score int
}

func addBonus(stud *Student) {
	stud.Score = stud.Score + 10
}

func main() {
	s1 := Student{"Alice", 45}
	fmt.Printf("Before Bonus: %s, Score: %d\n", s1.Name, s1.Score)

	addBonus(&s1)

	fmt.Printf("After Bonus: %s, Score: %d", s1.Name, s1.Score)
}
