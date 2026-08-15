package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

var version = "v1"

func main() {
	if v := os.Getenv("MY_DEMO_VERSION"); v != "" {
		version = v
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/ping", pingHandler)

	fmt.Println("my-demo starting on :8080")
	http.ListenAndServe(":8080", nil)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"service": "my-demo",
		"version": version,
		"time":    time.Now().Format("2006-01-02 15:04:05"),
	})
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "pong")
}
