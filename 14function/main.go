package main

import "fmt"

func main() {
	proadder(3, 5, 3, 6, 6, 5, 6, 39)

}

func adder(val int, val1 int) int {

	result := val + val1
	fmt.Println(result)
	return result
}

func proadder(valuess ...int) int {
	t1 := 0
	for _, t := range valuess {
		t1 -= t
	}
	fmt.Println(t1)
	return t1
}
