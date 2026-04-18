package main

import (
	"log"
	"net/http"
)

func main() {
	server := &http.Server{
		Addr:    ":8080",
		Handler: buildHTTPHandler(),
	}
	log.Printf("Starting server on %s", server.Addr)
	server.ListenAndServe()
}
