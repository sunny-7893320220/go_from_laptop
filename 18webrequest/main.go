package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://branchapp.in/"

func main() {
	respones, err := http.Get(url)

	if err != nil {
		panic(err)
	}
	fmt.Println(respones)
	defer respones.Body.Close()

	data, err := ioutil.ReadAll(respones.Body)

	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}
