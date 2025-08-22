package main

import "fmt"

func main() {
	var intArray [5]int
	intArray[0] = 1
	intArray[4] = 5
	fmt.Println(intArray)

	names := []string{"Tom", "Brad", "Leo"}
	names = append(names, "Chris")
	// fmt.Println(names)

	for i, _ := range names {
		fmt.Println(names[i])
	}

	students := map[string]int{"Albert": 99, "Marie": 90}
	students["Craig"] = 59
	fmt.Println(students["Albert"])
	score, exists := students["Jos"]
	fmt.Println(score, exists)
}
