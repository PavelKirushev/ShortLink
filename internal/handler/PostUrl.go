package handler

import (
	"io"
	"net/http"

	"github.com/PavelKirushev/ShortLink/internal/model"
	"github.com/PavelKirushev/ShortLink/internal/utils"
	"github.com/go-playground/validator/v10"
)

func PostUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusMethodNotAllowed)
		return
	}
	originalURL := string(body)

	validate := validator.New()
	val := model.UrlValidator{URL: originalURL}
	if err := validate.Struct(&val); err != nil {
		http.Error(w, "Failed to validate URL", http.StatusBadRequest)
	}
	shortID := utils.GenerateShortID()
	model.Urls[shortID] = originalURL
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortID + "\n"))
}
