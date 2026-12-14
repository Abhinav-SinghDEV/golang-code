package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string   `json:"coursename"`
	Price    int      `json:"price"`
	Platform string   `json:"website"`
	Password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Welcome to a class on JSON in golang")
	//EncodeJson()
	DecodeJson()
}
func EncodeJson() {
	//EncodeJson is used to convert golang objects into JSON
	//some of the data types in golang are not supported by JSON
	lcoCourses := []course{
		{"ReactJS Bootcamp", 299, "LearnCodeOnline.in", "abc123", []string{"web-dev", "js"}},
		{"MERN Bootcamp", 199, "LearnCodeOnline.in", "abc123", []string{"fullstack", "js"}},
		{"Angular Bootcamp", 299, "LearnCodeOnline.in", "abc123", nil},
	}
	//package this data as json data
	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)
}
func DecodeJson() {
	//DecodeJson is used to convert JSON data into golang objects
	jsonDataFromWeb := []byte(`
	{
		"coursename": "ReactJS Bootcamp",
		"price": 299,
		"website": "LearnCodeOnline.in",
		"tags": ["web-dev", "js"]
}
`)

	var lcoCourse course
	checkValid := json.Valid(jsonDataFromWeb)
	if !checkValid {
		panic("Invalid JSON data")
	}
	err := json.Unmarshal(jsonDataFromWeb, &lcoCourse)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Decoded course: %+v\n", lcoCourse)
}
