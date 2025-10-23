package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/PavelKirushev/ShortLink/internal/handler"
)

func generateShortID() string {
	bytes := make([]byte, 4)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.PostUrl)
	mux.HandleFunc("/{id}", handler.GetUrl)

	http.Handle("/", mux)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
