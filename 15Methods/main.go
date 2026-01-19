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
	sai.GetUser()
	sai.GetAge()
}

type User struct {
	User   string
	Id     string
	Status string
	Age    int
}

func (u User) GetUser() {
	fmt.Println("what is user status", u.Status)
}

func (age User) GetAge() {
	fmt.Println("the age of person is :", age.Age)
}
