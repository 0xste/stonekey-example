package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	for _, tt := range []struct {
		path, body string
		status     int
	}{
		{"/", "Hello from pod-1\n", http.StatusOK},
		{"/healthz", "", http.StatusOK},
		{"/other", "404 page not found\n", http.StatusNotFound},
	} {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler("pod-1").ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if w.Code != tt.status || w.Body.String() != tt.body {
				t.Errorf("GET %s = %d %q, want %d %q", tt.path, w.Code, w.Body, tt.status, tt.body)
			}
		})
	}
}
