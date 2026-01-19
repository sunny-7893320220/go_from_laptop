package main

import "fmt"

func main() {
	var age = 9

	if age >= 18 {
		fmt.Println("hey you are not teenager")
	} else {
		fmt.Println("hey you are teenager")
	}

	if age%2 == 0 {
		fmt.Println("it is diviseable by zero")
	} else {
		fmt.Println("the give number is not divisesble by 2")
	}
}
