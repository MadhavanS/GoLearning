package main

import (
	"fmt"
)

type Point struct {
	x int32
	y int32
}

func (p Point) setX(xx int32) {
	p.x = xx
}

func (p *Point) setY(yy int32) {
	p.y = yy
}

func main() {
	p1 := Point{3, 6}
	fmt.Println(p1)

	p2 := &Point{3, 6}
	p2.x = 10
	fmt.Println(*p2)

	p1.setY(30)
	p1.setX(323)
	fmt.Println(p1)
}
