package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Welcome to web verbs in golang")
	PerformGetRequest()
	//PerformPostJsonRequest()
}

func PerformGetRequest() {
	const myurl = "https://jsonplaceholder.typicode.com/posts"
	response, err := http.Get(myurl)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	fmt.Println("Status code is: ", response.StatusCode)
	fmt.Println("Content length is: ", response.ContentLength)

	content, _ := ioutil.ReadAll(response.Body)
	fmt.Println("Content is: ", string(content))
}

func PerformPostJsonRequest() {
	const myurl = "https://jsonplaceholder.typicode.com/posts"
	// fake json payload...:))
	requestBody := strings.NewReader(`
	{
		"title": "My first post",
		"body": "This is my first post",
		"userId": 1
	}
	`)
	response, _ := http.Post(myurl, "application/json", requestBody)
	defer response.Body.Close()
	content, _ := ioutil.ReadAll(response.Body)
	fmt.Println("Content is: ", string(content))
}
