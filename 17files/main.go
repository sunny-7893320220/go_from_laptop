package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	content := "Hey this is file i want to test"

	file, err := os.Create("./mytestfile.txt")
	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}

	fmt.Println(length)

	data, err := ioutil.ReadFile("./mytestfile.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}
