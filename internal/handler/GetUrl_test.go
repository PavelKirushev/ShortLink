package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/PavelKirushev/ShortLink/internal/model"
	"github.com/stretchr/testify/assert"
)

func Test_getUrl(t *testing.T) {
	testURLs := map[string]string{
		"abc123": "https://www.google.com",
		"def456": "https://yandex.ru/",
		"ghi789": "https://vk.com/",
	}

	type want struct {
		code        int
		contentType string
	}

	tests := []struct {
		name    string
		shortID string
		want    want
	}{
		{
			name:    "redirect existing short URL 1",
			shortID: "abc123",
			want:    want{code: http.StatusTemporaryRedirect, contentType: "text/plain"},
		},
		{
			name:    "redirect existing short URL 2",
			shortID: "def456",
			want:    want{code: http.StatusTemporaryRedirect, contentType: "text/plain"},
		},
		{
			name:    "not found short URL",
			shortID: "nonexistent",
			want:    want{code: http.StatusBadRequest, contentType: "text/plain; charset=utf-8"},
		},
		{
			name:    "empty",
			shortID: "",
			want:    want{code: http.StatusBadRequest, contentType: "text/plain; charset=utf-8"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := createURLHandlerWithData(testURLs)

			request := httptest.NewRequest(http.MethodGet, "/"+tt.shortID, nil)
			w := httptest.NewRecorder()

			handler(w, request)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, tt.want.code, res.StatusCode)
			assert.Equal(t, tt.want.contentType, res.Header.Get("Content-Type"))
		})
	}
}

func createURLHandlerWithData(testData map[string]string) http.HandlerFunc {
	for k, v := range testData {
		model.Urls[k] = v
	}

	return GetUrl
}
