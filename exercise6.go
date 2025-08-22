package main

import "fmt"

func main() {
	fmt.Println(greet("Valrie"))

	min, max := minMax(5, 2)
	fmt.Printf("Min: %d, Max: %d\n", min, max)

	num, err := safeSqrt(-2)
	fmt.Printf("SafeSquareRoot: %f, %v", num, err)
}

func greet(name string) string {
	return "Hello " + name
}

func minMax(a, b int) (int, int) {
	if a < b {
		return a, b
	}
	return b, a
}

func safeSqrt(x float64) (float64, error) {
	if x < 0 {
		return x, fmt.Errorf("x is less than 0")
	}
	return x, nil
}
