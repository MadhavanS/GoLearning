package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Printf("Please enter year of birth: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input, _ := strconv.Atoi(scanner.Text())
	// if err != nil {
	// 	panic(err)
	// }
	fmt.Printf("User Input: %d", (2025 - input))
}
