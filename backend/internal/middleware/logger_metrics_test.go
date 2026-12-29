package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRedactQueryString(t *testing.T) {
	got := redactQueryString("verify=01700000000&token=secret123&page=2&email=a@b.com")
	if strings.Contains(got, "01700000000") || strings.Contains(got, "secret123") || strings.Contains(got, "a%40b.com") {
		t.Fatalf("sensitive values leaked in redacted query: %s", got)
	}
	if !strings.Contains(got, "page=2") {
		t.Fatalf("expected non-sensitive param page=2 to remain, got: %s", got)
	}
}

func TestMetricsRegistryHandler(t *testing.T) {
	reg := NewMetricsRegistry()
	wrapped := reg.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	wrapped.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/checkout", nil))

	handler := reg.Handler("top-secret", nil)

	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without bearer token, got %d", unauth.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	req.Header.Set("Authorization", "Bearer top-secret")
	okResp := httptest.NewRecorder()
	handler.ServeHTTP(okResp, req)
	if okResp.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid bearer token, got %d", okResp.Code)
	}
	body := okResp.Body.String()
	if !strings.Contains(body, `ecom_http_requests_total{method="POST",status="201"} 1`) {
		t.Fatalf("expected request counter in metrics output, got:\n%s", body)
	}
}
