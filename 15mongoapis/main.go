package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Abhinav-SinghDEV/mongoapis/router"
)

func main() {
	fmt.Println("MongoDB API")
	r := router.Router()
	fmt.Println("Server is running on port 4000")
	log.Fatal(http.ListenAndServe(":4000", r))
	fmt.Println("Listening at port 4000...")
}
