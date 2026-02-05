package main

import (
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"colosseum/internal/httpapi"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := httpapi.NewServer()
	log.Printf("listening on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
