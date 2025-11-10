package main

import (
	"fmt"
	"myproject/handler"
	"net/http"
	"os"
)

func main() {

	mux := http.NewServeMux()
	mux.Handle("/", http.HandlerFunc(handler.IndexHandler))
	mux.Handle("/start", http.HandlerFunc(handler.StartHandler))

	port := ":8080"
	fmt.Println("Server running at http://localhost:8080")
	err := http.ListenAndServe(port, mux)
	if err != nil {
		fmt.Println("Error starting the server")
		os.Exit(1)
	}
}
