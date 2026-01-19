package main

import (
	"fmt"
	"math/rand"
)

func main() {
	random_number := rand.Intn(6) + 1

	fmt.Println("the random number is:", random_number)

	switch random_number {
	case 1:
		fmt.Println("dice value is 1")
	case 2:
		fmt.Println("Dice value is 2")
	case 3:
		fmt.Println("Dice value is 3")
	case 4:
		fmt.Println("Dice value is 4")
	case 5:
		fmt.Println("Dice value is 5")
	case 6:
		fmt.Println("Dice value is 6")
	default:
		fmt.Println("what was that")
	}
}
