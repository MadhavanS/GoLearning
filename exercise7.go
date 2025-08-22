package main

import "fmt"

type Car struct {
	Make string
	Year int
}

func (c Car) Description() {
	fmt.Printf("Make: %s, Year %d \n", c.Make, c.Year)
}

func (c *Car) UpgradeYear() {
	c.Year++
	c.Description()
}

func main() {
	tesla := Car{"Model S", 2010}
	tesla.Description()
	tesla.UpgradeYear()

	bmw := Car{"1M Coupe", 2011}
	bmw.Description()
	bmw.UpgradeYear()

	polestar := Car{"Polestar 4", 2024}
	polestar.Description()
	polestar.UpgradeYear()
}
