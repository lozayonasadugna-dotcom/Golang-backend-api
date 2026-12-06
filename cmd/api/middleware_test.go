package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecoverPanic(t *testing.T) {
	app := &application{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	panickingHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("simulated database crash")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/dishes", nil)

	app.recoverPanic(panickingHandler).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want 500", rr.Code)
	}
	if rr.Header().Get("Connection") != "close" {
		t.Errorf("got Connection header %q, want 'close'", rr.Header().Get("Connection"))
	}
}

func TestSecureHeaders(t *testing.T) {
	app := &application{}
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/dishes", nil)

	app.secureHeaders(nextHandler).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("got X-Content-Type-Options %q, want 'nosniff'", got)
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("got X-Frame-Options %q, want 'DENY'", got)
	}
}

func TestEnableCORSPreflight(t *testing.T) {
	app := &application{
		config: config{origins: []string{"http://localhost:3000"}},
	}
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler should not be called on OPTIONS preflight")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("OPTIONS", "/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")

	app.enableCORS(nextHandler).ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("got status %d, want 204", rr.Code)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("got Access-Control-Allow-Origin %q, want 'http://localhost:3000'", got)
	}
}

func TestRoutesApplyMiddleware(t *testing.T) {
	app := newTestApplication()
	app.config.origins = []string{"http://localhost:3000"}
	var logs bytes.Buffer
	app.logger = slog.New(slog.NewJSONHandler(&logs, nil))

	req := httptest.NewRequest(http.MethodOptions, "/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("X-Request-Id", "test-request")
	rr := httptest.NewRecorder()

	app.routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("got status %d, want 204", rr.Code)
	}
	if got := rr.Header().Get("X-Request-Id"); got != "test-request" {
		t.Errorf("got X-Request-Id %q, want %q", got, "test-request")
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("got X-Content-Type-Options %q, want %q", got, "nosniff")
	}
	var record map[string]any
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatalf("decode request log: %v", err)
	}
	if record["request_id"] != "test-request" || record["status"] != float64(http.StatusNoContent) || record["bytes"] != float64(0) {
		t.Errorf("request log = %v, want request ID, status 204, and 0 bytes", record)
	}
}

func TestSwaggerRouteServesGeneratedAPI(t *testing.T) {
	app := newTestApplication()
	req := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	rr := httptest.NewRecorder()

	app.routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("GET /swagger/doc.json status = %d, want 200", rr.Code)
	}
	for _, path := range []string{`"/v1/dishes"`, `"/v1/auth/login"`, `"/v1/orders"`, `"bearerAuth"`} {
		if !strings.Contains(rr.Body.String(), path) {
			t.Errorf("Swagger document does not contain %s", path)
		}
	}
}
