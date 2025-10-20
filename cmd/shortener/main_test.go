//package main
//
//import (
//	"net/http"
//	"net/http/httptest"
//	"testing"
//
//	"github.com/stretchr/testify/assert"
//)
//
//func Test_postUrl(t *testing.T) {
//	type want struct {
//		code        int
//		response    string
//		contentType string
//	}
//	type args struct {
//		w    http.ResponseWriter
//		r    *http.Request
//		want want
//	}
//	tests := []struct {
//		name string
//		args args
//	}{
//		// TODO: Add test cases.
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			postUrl(tt.args.w, tt.args.r)
//		})
//	}
//}
//
//func Test_getUrl_isolated(t *testing.T) {
//	testURLs := map[string]string{
//		"abc123": "https://www.google.com",
//		"def456": "https://yandex.ru/",
//		"ghi789": "https://vk.com/",
//	}
//
//	tests := []struct {
//		name        string
//		shortID     string
//		wantStatus  int
//		wantContent string
//	}{
//		{
//			name:        "redirect existing short URL 1",
//			shortID:     "abc123",
//			wantStatus:  http.StatusTemporaryRedirect,
//			wantContent: "text/plain",
//		},
//		{
//			name:        "redirect existing short URL 2",
//			shortID:     "def456",
//			wantStatus:  http.StatusTemporaryRedirect,
//			wantContent: "text/plain",
//		},
//		{
//			name:        "not found short URL",
//			shortID:     "nonexistent",
//			wantStatus:  http.StatusBadRequest,
//			wantContent: "text/plain; charset=utf-8",
//		},
//		{
//			name:        "empty",
//			shortID:     "",
//			wantStatus:  http.StatusBadRequest,
//			wantContent: "text/plain; charset=utf-8",
//		},
//	}
//
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			handler := createURLHandlerWithData(testURLs)
//
//			request := httptest.NewRequest(http.MethodGet, "/"+tt.shortID, nil)
//			w := httptest.NewRecorder()
//
//			handler(w, request)
//
//			res := w.Result()
//			defer res.Body.Close()
//
//			assert.Equal(t, tt.wantStatus, res.StatusCode)
//			assert.Equal(t, tt.wantContent, res.Header.Get("Content-Type"))
//		})
//	}
//}
//
//// Helper function to create a handler with specific test data
//func createURLHandlerWithData(testData map[string]string) http.HandlerFunc {
//	localURLs := make(map[string]string)
//	for k, v := range testData {
//		localURLs[k] = v
//	}
//
//	return func(w http.ResponseWriter, r *http.Request) {
//		shortID := r.URL.Path[1:]
//		originalURL, exists := localURLs[shortID]
//
//		if !exists {
//			http.Error(w, "Not found", http.StatusBadRequest)
//			return
//		}
//
//		w.Header().Set("Content-Type", "text/plain")
//		http.Redirect(w, r, originalURL, http.StatusTemporaryRedirect)
//	}
//}
