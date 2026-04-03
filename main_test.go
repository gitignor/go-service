package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// helper to create test server mux
func setupTestMux() http.Handler {
	cfg := Config{
		Port:            "8000",
		ResponseMessage: "test response",
		AllowOrigin:     "*",
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", methodHandler(http.MethodGet, cfg.AllowOrigin, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		setCommonHeaders(w, cfg.AllowOrigin)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(cfg.ResponseMessage))
	}))

	mux.HandleFunc("/health", methodHandler(http.MethodGet, cfg.AllowOrigin, func(w http.ResponseWriter, r *http.Request) {
		setCommonHeaders(w, cfg.AllowOrigin)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	mux.HandleFunc("/ready", methodHandler(http.MethodGet, cfg.AllowOrigin, func(w http.ResponseWriter, r *http.Request) {
		setCommonHeaders(w, cfg.AllowOrigin)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	}))

	return mux
}

func TestRoot_OK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	setupTestMux().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHealth_OK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	setupTestMux().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if w.Body.String() != "ok" {
		t.Fatalf("expected body ok, got %s", w.Body.String())
	}
}

func TestReady_OK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	w := httptest.NewRecorder()

	setupTestMux().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if w.Body.String() != "ready" {
		t.Fatalf("expected body ready, got %s", w.Body.String())
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	setupTestMux().ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
}

func TestNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()

	setupTestMux().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}
