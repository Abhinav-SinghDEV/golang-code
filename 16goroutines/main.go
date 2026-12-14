package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup
var mu sync.Mutex
var signals []string

func main() {
	//go greeter("Hello")
	//greeter("World")
	websiteList := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.youtube.com",
		"https://www.amazon.com",
	}
	for _, website := range websiteList {
		wg.Add(1)
		go getStatusCode(website)
	}
	wg.Wait()
}

// func greeter(s string) {
// 	for i := 0; i < 6; i++ {
// 		time.Sleep(100 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

func getStatusCode(endpoint string) {
	resp, err := http.Get(endpoint)
	if err != nil {
		fmt.Println("OOPs error occured")
	} else {
		mu.Lock()
		signals=append(signals,endpoint)
		mu.Unlock()
		fmt.Printf("%d status code for %s\n", resp.StatusCode, endpoint)
	}
	wg.Done()
}
