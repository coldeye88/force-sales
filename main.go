package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello World! Github Actions")
}

func main() {
	http.HandleFunc("/", helloHandler)

	log.Println("Server running on port 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
