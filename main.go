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
	if err := json.NewEncoder(w).Encode(msg); err != nil {
		log.Printf("encode error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal"}`))
		return
	}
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
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
