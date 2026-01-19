package main

import (
	"fmt"
	"sort"
)

func main() {
	var List = []string{"apple", "banana", "orange"}

	fmt.Println(List)

	List = append(List, "mango", "pinapple")

	fmt.Println(List)
	fmt.Println(len(List))

	fmt.Println(List[2:])

	high_school := make([]int, 3)

	high_school[0] = 6
	high_school[1] = 5
	high_school[2] = 4

	high_school = append(high_school, 3, 2, 1)
	// fmt.Println(high_school)
	fmt.Println(len(high_school))

	sort.Ints(high_school)

	// fmt.Println(high_school)

	var coures = []string{"react", "java", "python", "ruby"}

	coures = append(coures[:1], coures[2:]...)

	fmt.Println(coures)
}
