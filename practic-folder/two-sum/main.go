package main

import "fmt"

func twosum(num []int, target int) [][]int {
	var result [][]int
	for i := 0; i < len(num); i++ {
		for j := i + 1; j < len(num); j++ {
			if num[i]+num[j] == target {
				result = append(result, []int{i, j})
				fmt.Println("Pair found:/n", i, j)
				fmt.Println("Pair found:", num[i], num[j])
			}
		}
	}
	return result
}

func main() {
	num := []int{5, 4, 2, 3, 4, 5, 6, 8, 5}
	target := 10
	twosum(num, target)
}
