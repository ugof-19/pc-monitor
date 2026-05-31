package main

import (
	"fmt"
	"net/http"

	"pcm/api"
)

func main() {
	api.StartCollector()

	http.HandleFunc("/api/status", api.HandleStatus)
	http.HandleFunc("/api/config", api.HandleConfig)
	http.HandleFunc("/health", api.HandleHealth)

	fmt.Println("PC Monitor API starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}