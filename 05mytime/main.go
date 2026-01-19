package main

import (
	"fmt"
	"time"
)

func main() {
	days := time.Now()

	fmt.Println(days)

	fmt.Println(days.Format("15:04:05"))
}
