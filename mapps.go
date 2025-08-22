// 320705-112057-341297-644402-487234-665808-108251-566687

package main

import (
	"fmt"
)

func main() {
	var mp map[string]int = map[string]int{
		"apple":  3,
		"orange": 6,
		"peach":  9,
	}
	fmt.Println(mp)
	fmt.Println(mp["apple"])
	mp["grape"] = 8
	fmt.Println(mp)
	delete(mp, "grape")
	fmt.Println(mp)

	fmt.Println("If key exist:: ")
	val, ok := mp["apple"] // val - 3, ok - true(apple exist, else false)
	fmt.Println(val, ok)

}
