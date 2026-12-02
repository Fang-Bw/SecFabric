package mockvendor

import (
	"net/http/httptest"
	"testing"
)

func TestAuthenticationRejectsMissingCredential(t *testing.T) {
	server := New(42, "fake-gateway-secret")
	request := httptest.NewRequest("GET", "/", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != 401 {
		t.Fatalf("missing credentials: got HTTP %d, want 401", response.Code)
	}
}
