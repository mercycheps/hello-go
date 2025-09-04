package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Message struct {
	Message string `json:"message"`
	Time    string `json:"time"`
	Host    string `json:"host,omitempty"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	msg := Message{
		Message: "hello from go",
		Time:    time.Now().Format(time.RFC3339),
		Host:    os.Getenv("HOSTNAME"),
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(msg)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/health", healthHandler)

	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	log.Printf("Server running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
