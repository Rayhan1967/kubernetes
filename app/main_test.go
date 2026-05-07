package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(homeHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Hello from DevOps App!") {
		t.Errorf("expected body to contain greeting, got %s", rr.Body.String())
	}
}

func TestHealthHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(healthHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, `"status": "healthy"`) {
		t.Errorf("expected healthy status, got %s", body)
	}
}

func TestReadyHandler_NotReady(t *testing.T) {
	isReady.Store(false)

	req, err := http.NewRequest("GET", "/health/ready", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(readyHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status %d, got %d", http.StatusServiceUnavailable, rr.Code)
	}
}

func TestReadyHandler_Ready(t *testing.T) {
	isReady.Store(true)
	defer isReady.Store(false)

	req, err := http.NewRequest("GET", "/health/ready", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(readyHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, `"status": "ready"`) {
		t.Errorf("expected ready status, got %s", body)
	}
}

func TestOrderHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/order?amount=99.99", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(orderHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, `"status": "completed"`) {
		t.Errorf("expected completed status, got %s", body)
	}
}

func TestLoginHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/login?method=password", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(loginHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, `"login_status": "success"`) {
		t.Errorf("expected success login, got %s", body)
	}
}

func TestLoginHandler_DefaultMethod(t *testing.T) {
	req, err := http.NewRequest("GET", "/login", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(loginHandler)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestStatusWriter_WriteHeader(t *testing.T) {
	rr := httptest.NewRecorder()
	sw := &statusWriter{
		ResponseWriter: rr,
		statusCode:    http.StatusOK,
		written:       false,
	}

	sw.WriteHeader(http.StatusCreated)

	if sw.statusCode != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, sw.statusCode)
	}

	sw.WriteHeader(http.StatusBadRequest)

	if sw.statusCode != http.StatusCreated {
		t.Errorf("WriteHeader should not overwrite status after first call")
	}
}

func TestStatusWriter_Write(t *testing.T) {
	rr := httptest.NewRecorder()
	sw := &statusWriter{
		ResponseWriter: rr,
		statusCode:    http.StatusOK,
		written:       false,
	}

	n, err := sw.Write([]byte("test"))

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if n != 4 {
		t.Errorf("expected 4 bytes written, got %d", n)
	}
	if !sw.written {
		t.Error("expected written to be true after Write")
	}
}

func TestMetricsMiddleware(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)

	handler := metricsMiddleware(mux)

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestMetricsMiddleware_TracksMetrics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)

	handler := metricsMiddleware(mux)

	for i := 0; i < 5; i++ {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
	}
}