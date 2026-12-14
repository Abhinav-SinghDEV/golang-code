package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("Welcome to a class on Switch Case")
	dicenumber := rand.Intn(6) + 1
	fmt.Println("The value of dice is ", dicenumber)

	switch dicenumber {
	case 1:
		fmt.Println("You got 1")
	case 2:
		fmt.Println("You got 2")
	case 3:
		fmt.Println("You got 3")
	case 4:
		fmt.Println("You got 4")
	case 5:
		fmt.Println("You got 5")
	default:
		fmt.Println("You got 6")
	}
}
