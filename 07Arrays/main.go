package main

import (
	"fmt"
)

func main() {

	var Non_Veg_List [5]string

	Non_Veg_List[0] = "chicken"
	Non_Veg_List[1] = "motton"
	Non_Veg_List[2] = "fish"
	Non_Veg_List[3] = ""

	fmt.Println("the list of non-veg-list is :", Non_Veg_List)
	fmt.Println("the list of non-veg-list is :", len(Non_Veg_List))

	List := [10]int{1, 2, 3, 4, 5, 6, 8}
	fmt.Println(List)
	fmt.Println(len(List))

	fmt.Println(List[6])
}
