package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	store := NewStore()
	server := NewServer(store)
	router := mux.NewRouter()

	router.HandleFunc("/api/boards", server.GetBoardsHandler).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/boards", server.CreateBoardHandler).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/boards/{id}", server.GetBoardHandler).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/boards/{id}/lists", server.CreateListHandler).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/boards/{id}/cards", server.CreateCardHandler).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/command", server.NLPCommandHandler).Methods("POST", "OPTIONS")

	// CORS Middleware
	corsHandler := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server listening on port %s", port)

	// Wrap the router with the CORS handler
	log.Fatal(http.ListenAndServe(":"+port, corsHandler(router)))
}
