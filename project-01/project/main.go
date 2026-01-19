package main

import (
	"fmt"
	"log"
)

func Getuser() {
	name := ""
	fmt.Println("Enter your name:")
	fmt.Scanln(&name)
	fmt.Printf("welcome %v lets play the game", name)
}

func Betbalance() {
	balancer := uint(100)
	fmt.Println("Enter your bet amount:")
	var bet uint
	fmt.Scanln(&bet)
	if bet > balancer {
		log.Fatal("Insufficient balance")
		if bet <= 0 {
			log.Fatal("Invalid bet amount")
		} else {
			balancer = balancer - bet
			fmt.Printf("Your remaining balance is %v", balancer)
		}
	}
}
func main() {
	Getuser()
	Betbalance()
}
