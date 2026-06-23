package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"url_shortener/store"
)

// - encoding/json — convert Go structs to/from JSON.
// - net/http — build the HTTP server.
// - url_shortener/store — our own store package.

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Code string `json:"code"`
}

var memoryStore = store.NewMemoryStore()

func shortenHandler(w http.ResponseWriter, r *http.Request) {
	// w http.ResponseWriter, r *http.Request
	// http.MethodPost
	// http.MethodGet
	// http.MethodPatch
	// http.MethodPut
	// http.MethodDelete
	// http.Error(w, "some error", http.StatusMethodNotAllowed)
	// http.Error(w, "invalid json", http.StatusBadRequest)
	// http.HandleFunc("/", function)
	// http.ListenAndServe(addr, nil)

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.URL == "" {
		http.Error(w, "url required", http.StatusBadRequest)
		return
	}

	code := memoryStore.Save(req.URL)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ShortenResponse{Code: code})
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[len("/"):]

	url, ok := memoryStore.Find(code)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func main() {
	// mux its short for multiplexer, and its the router, maps the route with the respective function
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port

	fmt.Printf("Serving at %s\n", addr)

	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/", redirectHandler)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
// go mod init "project_name" -> its like the cargo new
// go mod tidy  -> its like the npm install
