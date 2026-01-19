package main

import "fmt"

func main() {
	var array = []int{9, 8, 6, 7, 8, 4, 6}
	name := make(map[int]bool)
	for _, num := range array {
		_, exits := name[num] // return the value and if it exists or not
		if !exits {           // if it does not exist
			name[num] = true // add it to the map
		} else {
			fmt.Println("duplicate found", num)
		}
	}
}
