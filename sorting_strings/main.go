package main

import (
	"fmt"
	"sort"
)

func main() {
	string := []string{"banana", "apple", "orange", "grape", "kiwi"}
	fmt.Println("Original slice:", string)
	sort.Strings(string)
	fmt.Println("Sorted slice:", string)
	// Sorting in reverse order
	sort.Sort(sort.Reverse(sort.StringSlice(string)))
	fmt.Println("Sorted slice in reverse order:", string)
}
