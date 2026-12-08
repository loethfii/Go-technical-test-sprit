package localmcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndBrowserOriginPolicy(t *testing.T) {
	handler := Handler(nil, func(context.Context) error { return nil })
	req := httptest.NewRequest(http.MethodGet, "http://localhost/healthz", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != 200 {
		t.Fatalf("health: %d", response.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "http://localhost/mcp", nil)
	req.Header.Set("Origin", "https://example.invalid")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != 403 {
		t.Fatalf("cross-origin request was not rejected: %d", response.Code)
	}
}
