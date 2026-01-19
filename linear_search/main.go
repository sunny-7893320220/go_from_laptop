package main

import (
	"fmt"
	"sort"
)

func linearsearch(item []string, val string) {
	found := false
	for i := range item {
		if item[i] == val {
			fmt.Println(i + 1)
			found = true
		}
	}
	if !found {
		fmt.Println("not found")
	}

}

func main() {
	item := []string{"banana", "apple", "orange", "grape", "kiwi"}
	sort.Strings(item)
	fmt.Println(item)
	linearsearch(item, "orange")
}
