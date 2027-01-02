package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func get(claims map[string]show, path string) string {
	w := httptest.NewRecorder()
	handler(claims).ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w.Body.String()
}

func TestOneBrokenClaimLeavesTheOthers(t *testing.T) {
	claims := map[string]show{
		"postgres": func(context.Context) (string, error) { return "", errors.New("host=internal") },
		"bucket":   func(context.Context) (string, error) { return "files", nil },
	}
	if got, want := get(claims, "/"), "bucket: files\npostgres: doesn't answer\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSecretIsReadAgainAndNeverShown(t *testing.T) {
	file := filepath.Join(t.TempDir(), "API_KEY")
	claims := map[string]show{"secret": secret(file)}
	for value, want := range map[string]string{"hunter2": "secret: a value of 7 characters\n", "changed-it": "secret: a value of 10 characters\n"} {
		if err := os.WriteFile(file, []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := get(claims, "/"); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
