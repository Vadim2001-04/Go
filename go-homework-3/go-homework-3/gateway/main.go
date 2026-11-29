package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "pong")
	})

	log.Println("Gateway service started on port 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Gateway server error: %v", err)
	}
}
