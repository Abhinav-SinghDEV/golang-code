package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Welcome to my maths package")
	//var myNumberOne int = 2
	//var myNumberTwo float64 = 3.5
	//fmt.Printrln("The sum of", myNumberOne, "and", myNumberTwo, "is", (myNumberOne)+(int)myNumberTwo)..// it will lose the decimal part of myNumberTwo

	// random  numer
	rand.Seed(time.Now().UnixNano())
	fmt.Println(rand.Intn(5)+1)
}
