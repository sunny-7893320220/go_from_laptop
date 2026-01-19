package main

import (
	"fmt"
)

var a int = 5

func main() {
	isFactorsPresent := false
	for i := 2; i < a; i++ {
		if a%i == 0 {
			fmt.Println(i)
			isFactorsPresent = true
			break
		}

	}
	if !isFactorsPresent {
		fmt.Println("it is a prime number")
	} else {
		fmt.Println("it is not a prime number")
	}

}
