package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	serverID := os.Getenv("SERVER_ID")
	if serverID == "" {
		serverID = "unknown"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		log.Printf("Server %s: ได้รับงานแล้ว!", serverID)
		fmt.Fprintf(w, "Hello from Backend Server [%s]", serverID)
	})

	log.Printf("Backend %s running on port 8080...", serverID)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
