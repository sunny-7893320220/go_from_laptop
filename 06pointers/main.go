package main

import (
	"fmt"
)

func main() {
	fmt.Println("hey this is pointer ")

	// var one *int

	// fmt.Println(one)
	// fmt.Println(&one)

	// number := 5

	// str := &number

	// println(str)

	// println(*str)
	// *str = *str + 24

	// println("the new value of pointer srt is : ", *str)

	// var q int = 7

	// var p *int

	// p = &q

	// fmt.Println(p)

	var prt = new(int)
	*prt = 6
	fmt.Println(*prt)
	fmt.Println(&prt)
	fmt.Println(prt)

}
