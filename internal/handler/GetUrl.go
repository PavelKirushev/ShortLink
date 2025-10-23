package handler

import (
	"github.com/PavelKirushev/ShortLink/internal/model"
	"net/http"
)

func GetUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET allowed", http.StatusBadRequest)
		return
	}
	shortID := r.URL.Path[1:]

	originalURL, exists := model.Urls[shortID]

	if !exists {
		http.Error(w, "Not found", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	http.Redirect(w, r, originalURL, http.StatusTemporaryRedirect)
}
