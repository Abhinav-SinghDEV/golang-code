package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Channels in Golang")
	mych := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(2)
	go func(ch chan int, wg *sync.WaitGroup) {
		fmt.Println(<-mych)
		wg.Done()
	}(mych, wg)

	go func(ch chan int, wg *sync.WaitGroup) {
		mych <- 5
		wg.Done()
	}(mych, wg)

	wg.Wait()
}
