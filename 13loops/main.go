package main

import (
	"fmt"
)

func main() {
	days := []string{"monday", "thuesday", "wednedays", "tuesday", "friday"}

	fmt.Println(days)
	for i := range days {
		fmt.Println(days[i])
	}
}
