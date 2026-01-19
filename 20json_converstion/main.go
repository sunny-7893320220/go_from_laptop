package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	fmt.Println("welcome to the 20th program")
	fmt.Println("this is a json conversion")
	// jsonconversion()
	decodejson()
	// key_value()
}

type Course struct {
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Rating   int    `json:"rating"`
	Password string `json:"password"`
}

func jsonconversion() {
	courses := []Course{
		{"reactjs", 299, 4, "1234"},
		{"python", 199, 5, "567"},
		{"javascript", 299, 3, "8910"},
	}

	data, err := json.MarshalIndent(courses, "", " \t")
	if err != nil {
		panic(err)

	}
	fmt.Println(string(data))
}

func decodejson() {

	decode := []byte(`
	        {   
				"name": "javascript",
                "price": 299,
                "rating": 3,
                "password": "8910"
        	}
	`)

	var store_data Course
	jsonValid := json.Valid(decode)
	fmt.Println("is json valid:", jsonValid)
	json.Unmarshal(decode, &store_data)
	fmt.Println(store_data)

	var store_data1 map[string]interface{}
	json.Unmarshal(decode, &store_data1)
	fmt.Println(store_data1)

	for key, value := range store_data1 {
		fmt.Printf("key: %v, value: %v\n", key, value)
	}
}
