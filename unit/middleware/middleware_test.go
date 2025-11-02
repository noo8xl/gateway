package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/gateway/middlewares"
)

func TestAuthMiddleware_ValidKey(t *testing.T) {

	req, err := http.NewRequest("GET", "/get-catalog/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "valid-key")

	pb := initMockAuthClientService()
	rr := httptest.NewRecorder()
	handler := middlewares.AuthMiddleware(http.HandlerFunc(mockHandler), *pb)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}
