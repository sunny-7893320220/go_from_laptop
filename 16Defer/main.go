package main

import (
	"fmt"
)

func main() {
	fmt.Println("hey this is line one")
	defer fmt.Println("hey this secound line")
	mydefer()

}

func mydefer() {

	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
}
