package main

import (
	"fmt"
	"sort"
)

func main() {
	numbers := []int{5, 3, 8, 6, 2, 7, 4, 1}
	fmt.Println("Original slice:", numbers)
	sort.Ints(numbers)
	fmt.Println("Sorted slice:", numbers)
	// Sorting in descending order
	sort.Sort(sort.Reverse(sort.IntSlice(numbers)))
	fmt.Println("Sorted slice in descending order:", numbers)
}
