package main

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
)

var Urls = make(map[string]string)

func generateShortID() string {
	bytes := make([]byte, 4)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func postUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	originalURL := string(body)

	shortID := generateShortID()
	Urls[shortID] = originalURL
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(shortID + "\n"))
}

func getUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET allowed", http.StatusBadRequest)
		return
	}
	shortID := r.URL.Path[1:]

	originalURL, exists := Urls[shortID]

	if !exists {
		http.Error(w, "Not found", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	http.Redirect(w, r, originalURL, http.StatusTemporaryRedirect)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", postUrl)
	mux.HandleFunc("/{id}", getUrl)

	http.Handle("/", mux)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
