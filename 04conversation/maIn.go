package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("plz rate my pizza form 1 to 5:")

	fmt.Println("welcome to you place")

	reader := bufio.NewReader(os.Stdin)

	input, _ := reader.ReadString('\n')
	fmt.Println("thanks for the rating", input)

	output, err := strconv.ParseFloat(strings.TrimSpace(input), 32)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("your rating is ", output+1)
	}

}
