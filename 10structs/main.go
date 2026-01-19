package main

import (
	"fmt"
)

func main() {
	sai := User{
		"krishna",
		"123",
		"true",
		23,
	}

	fmt.Println(sai)
	fmt.Println(sai.User)
}

type User struct {
	User   string
	Id     string
	Status string
	Age    int
}
