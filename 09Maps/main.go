package main

import "fmt"

func main() {
	lang := make(map[string]string)

	lang["s"] = "sai"
	lang["k"] = "Krishna"
	lang["j"] = "jaman"

	fmt.Println("the short form of s is :", lang["s"])

	delete(lang, "k")

	fmt.Println(lang)
	fmt.Println(len(lang))

	for key, value := range lang {
		fmt.Println("the key is %v, the value is %v\n", key, value)
	}
}
