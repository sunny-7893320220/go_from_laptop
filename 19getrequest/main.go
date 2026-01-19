package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("welcome to the 19th program")
	fmt.Println("this is a get request")
	Getrequest()
	Postrequest()

}
func Getrequest() {
	const url = "http://localhost:8000/get"

	response, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	data, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	fmt.Println("response status code:", response.StatusCode)
	fmt.Println(len(data))
}

func Postrequest() {
	const url = "http://localhost:8000/post"

	responeseboby := `{"name":"branch","age":23}`
	data, err := http.Post(url, "application/json", strings.NewReader(responeseboby))
	if err != nil {
		panic(err)
	}
	defer data.Body.Close()
	respons, err := ioutil.ReadAll(data.Body)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(respons))
	fmt.Println("response status code:", data.StatusCode)

}
