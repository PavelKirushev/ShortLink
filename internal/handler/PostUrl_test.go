package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_postUrl(t *testing.T) {

	type want struct {
		code        int
		contentType string
		response    string
	}

	tests := []struct {
		name string
		URL  string
		want want
	}{
		{
			name: "post URL 1",
			URL:  "https://www.google.com",
			want: want{
				code:        http.StatusCreated,
				contentType: "text/plain",
				response:    `^[A-Za-z0-9]{8}$`,
			},
		},
		{
			name: "post URL 2",
			URL:  "https://yandex.ru/",
			want: want{
				code:        http.StatusCreated,
				contentType: "text/plain",
				response:    `^[A-Za-z0-9]{8}$`,
			},
		},
		{
			name: "post URL 3",
			URL:  "https://vk.com/",
			want: want{
				code:        http.StatusCreated,
				contentType: "text/plain",
				response:    `^[A-Za-z0-9]{8}$`,
			},
		},
		{
			name: "post incorrect URL",
			URL:  "somebody once told me",
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				response:    ``,
			},
		},
		{
			name: "post empty URL",
			URL:  "",
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				response:    ``,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := PostUrl

			request := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(tt.URL))
			w := httptest.NewRecorder()

			handler(w, request)

			res := w.Result()
			defer res.Body.Close()

			assert.Equal(t, tt.want.code, res.StatusCode)
			assert.Equal(t, tt.want.contentType, res.Header.Get("Content-Type"))
		})
	}
}
