package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSMiddleware(t *testing.T) {
	cfg := Config{
		AllowedOrigins: []string{"https://example.com"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	handler := Middleware(cfg)(nextHandler)

	// Test 1: Non-CORS request
	req1, _ := http.NewRequest("GET", "/", nil)
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Errorf("Expected 200 for non-CORS, got %v", rr1.Code)
	}

	// Test 2: Valid CORS Origin
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set("Origin", "https://example.com")
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Errorf("Expected 200 for valid CORS, got %v", rr2.Code)
	}
	if rr2.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Errorf("Missing or invalid CORS header")
	}

	// Test 3: Invalid CORS Origin
	req3, _ := http.NewRequest("GET", "/", nil)
	req3.Header.Set("Origin", "https://malicious.com")
	rr3 := httptest.NewRecorder()
	handler.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusForbidden {
		t.Errorf("Expected 403 for invalid CORS, got %v", rr3.Code)
	}

	// Test 4: Preflight Request
	req4, _ := http.NewRequest("OPTIONS", "/", nil)
	req4.Header.Set("Origin", "https://example.com")
	rr4 := httptest.NewRecorder()
	handler.ServeHTTP(rr4, req4)
	if rr4.Code != http.StatusNoContent {
		t.Errorf("Expected 204 for preflight, got %v", rr4.Code)
	}
	if rr4.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Errorf("Missing allow-methods header on preflight")
	}
}
