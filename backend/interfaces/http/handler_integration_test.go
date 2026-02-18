package http_test

import (
	"encoding/json"
	"feature-flags-backend/core/application"
	"feature-flags-backend/infrastructure/memory"
	handler "feature-flags-backend/interfaces/http"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setupServer(t *testing.T) *httptest.Server {
	t.Helper()
	repo := memory.NewFlagRepository()
	service := application.NewFlagService(repo)
	mux := http.NewServeMux()
	handler.NewFlagHandler(service).Register(mux)
	return httptest.NewServer(mux)
}

type flagResponse struct {
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func TestCreateFlagIntegration(t *testing.T) {
	t.Run("creates a flag and retrieves it", func(t *testing.T) {
		srv := setupServer(t)
		defer srv.Close()

		resp, err := http.Post(srv.URL+"/api/flags", "application/json",
			strings.NewReader(`{"key":"my-feature","enabled":true}`))
		if err != nil {
			t.Fatalf("POST request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}

		var created flagResponse
		json.NewDecoder(resp.Body).Decode(&created)
		if created.Key != "my-feature" || !created.Enabled {
			t.Fatalf("unexpected response: %+v", created)
		}

		getResp, err := http.Get(srv.URL + "/api/flags/my-feature")
		if err != nil {
			t.Fatalf("GET request failed: %v", err)
		}
		defer getResp.Body.Close()

		if getResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", getResp.StatusCode)
		}

		var fetched flagResponse
		json.NewDecoder(getResp.Body).Decode(&fetched)
		if fetched.Key != "my-feature" || !fetched.Enabled {
			t.Fatalf("GET returned unexpected data: %+v", fetched)
		}
	})

	t.Run("returns 409 for duplicate key", func(t *testing.T) {
		srv := setupServer(t)
		defer srv.Close()

		body := strings.NewReader(`{"key":"dup","enabled":false}`)
		resp, _ := http.Post(srv.URL+"/api/flags", "application/json", body)
		resp.Body.Close()

		body = strings.NewReader(`{"key":"dup","enabled":true}`)
		resp, err := http.Post(srv.URL+"/api/flags", "application/json", body)
		if err != nil {
			t.Fatalf("POST request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("expected 409, got %d", resp.StatusCode)
		}

		var errResp errorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		if errResp.Error == "" {
			t.Fatal("expected error message in body")
		}
	})

	t.Run("returns 400 for empty key", func(t *testing.T) {
		srv := setupServer(t)
		defer srv.Close()

		resp, err := http.Post(srv.URL+"/api/flags", "application/json",
			strings.NewReader(`{"key":"","enabled":true}`))
		if err != nil {
			t.Fatalf("POST request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 400 for invalid key format", func(t *testing.T) {
		srv := setupServer(t)
		defer srv.Close()

		resp, err := http.Post(srv.URL+"/api/flags", "application/json",
			strings.NewReader(`{"key":"bad key!","enabled":true}`))
		if err != nil {
			t.Fatalf("POST request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 400 for invalid JSON body", func(t *testing.T) {
		srv := setupServer(t)
		defer srv.Close()

		resp, err := http.Post(srv.URL+"/api/flags", "application/json",
			strings.NewReader(`not json`))
		if err != nil {
			t.Fatalf("POST request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("created flag appears in list", func(t *testing.T) {
		srv := setupServer(t)
		defer srv.Close()

		http.Post(srv.URL+"/api/flags", "application/json",
			strings.NewReader(`{"key":"feat-a","enabled":true}`))
		http.Post(srv.URL+"/api/flags", "application/json",
			strings.NewReader(`{"key":"feat-b","enabled":false}`))

		resp, err := http.Get(srv.URL + "/api/flags")
		if err != nil {
			t.Fatalf("GET request failed: %v", err)
		}
		defer resp.Body.Close()

		var flags []flagResponse
		json.NewDecoder(resp.Body).Decode(&flags)
		if len(flags) != 2 {
			t.Fatalf("expected 2 flags, got %d", len(flags))
		}
	})
}
