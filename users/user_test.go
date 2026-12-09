package users

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetUserReturnsUser(t *testing.T) {
	expected := User{ID: "1", Name: "Ada", Email: "ada@example.com"}
	handler := NewUserHandler(NewStubUserStore(expected))
	request := httptest.NewRequest(http.MethodGet, "/user/1", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	var received User
	if err := json.Unmarshal(response.Body.Bytes(), &received); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	
	if received != expected {
		t.Fatalf("response user = %+v, expected %+v", received, expected)
	}
}