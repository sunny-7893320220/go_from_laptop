package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Entry your rating:")

	intput, _ := reader.ReadString('\n')
	fmt.Println("thanking for rating", intput)
}
