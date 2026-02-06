package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type MainResponse struct {
	Hostname string `json:"hostname"`
	DateTime string `json:"datetime"`
}

type HealthResponse struct {
	Message string `json:"message"`
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	now := time.Now()
	datetime := now.Format("2006-01-02 15:04:05")

	response := MainResponse{
		Hostname: hostname,
		DateTime: datetime,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Message: "up",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func downHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Server shutting down intentionally via /down endpoint")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Server is going down"})

	// Force panic to crash the server
	go func() {
		time.Sleep(100 * time.Millisecond)
		panic("Server intentionally crashed via /down endpoint")
	}()
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/health-check", healthCheckHandler)
	http.HandleFunc("/down", downHandler)

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
