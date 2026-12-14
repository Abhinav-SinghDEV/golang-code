package main

import "fmt"

func main() {
	fmt.Println("Welcome to a class on Pointers")
	var ptr *int
	//fmt.Println("The value of pointer is ", ptr)
	mynumer:= 23
	ptr = &mynumer
	fmt.Println("The value of pointer is ", ptr)
	fmt.Println("The value of mynumer is ", mynumer)
	fmt.Println("The value of pointer is ", *ptr)
	*ptr=*ptr+2
	fmt.Println("The new value is ", mynumer)
}
