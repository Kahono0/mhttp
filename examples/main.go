package main

import (
	"log"

	"github.com/Kahono0/mhttp"
	"github.com/Kahono0/mhttp/request"
	"github.com/Kahono0/mhttp/response"
)

func main() {
	server := mhttp.NewServer(":8080")

	server.HandleFunc("/", func(w *response.Response, r *request.Request) {
		w.Write([]byte("Hello, World!\n"))
	})

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}

	log.Println("Server stopped")
}
