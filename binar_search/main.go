package main

import (
	"fmt"
)

func binarysearch(item []int, val int) {
	min := 0
	mix := len(item)
	for min <= mix {
		mid := (min + mix) / 2
		if val == item[mid] {
			fmt.Println(mid)
			return
		} else if val > item[mid] {
			min = mid + 1

		} else {
			mix = mid - 1
		}
	}
	fmt.Println("item not found")
}
func main() {
	item := []int{11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	binarysearch(item, 12)
	fmt.Println(len(item))
}
