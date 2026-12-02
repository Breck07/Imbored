package main

/*
	Main server file to start the server and handle endpoints
*/

import (
	"encoding/json"
	"log"
	"net/http"
)

const API_KEY = "vetoapikey123" // Dummy Key for now, this can be sent to github just change in production

func main() {
	// Initialize server mux
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json") // Set the return header
		response := map[string]string{
			"status":  "healthy",
			"service": "vetobyte server",
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	})

	// Test endpoint for testing authentication middleware
	mux.Handle("GET /authtest", AuthMiddleware(
		// Inject the middleware, then pass in the next function
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			response := map[string]string{
				"message": "Authentication Successful",
			}

			json.NewEncoder(w).Encode(response)
		}),
	))

	// Initialize the server with adderess and mux handler
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Printf("Vetobyte server starting on port%v", server.Addr)
	// Start server and handle errors
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

}

// API Authentication middleware
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != API_KEY {
			http.Error(w, "Unautherized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
