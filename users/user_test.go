package users

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetUser(t *testing.T) {
	expected := User{ID: "1", Name: "Ada", Email: "ada@example.com"}
	handler := NewUserHandler(NewStubUserStore(expected))
	request := httptest.NewRequest(http.MethodGet, "/user/1", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertStatus(http.StatusOK, response.Code, t)
	assertJSONResponse(expected, response.Body, t)
}

func TestCreateUser(t *testing.T) {
	dummyUserDetail := User{
		ID:    "1",
		Name:  "joe",
		Email: "joe@gmail.com",
	}

	expected := map[string]string{
		"message": "Successfully created user",
	}

	body, err := json.Marshal(dummyUserDetail)
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}

	store := NewStubUserStore()
	handler := NewUserHandler(store)
	request := httptest.NewRequest(http.MethodPost, "/user", bytes.NewReader(body))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertStatus(http.StatusCreated, response.Code, t)
	assertJSONResponse(expected, response.Body, t)

	saved, err := store.GetUser("1")

	if err != nil {
		t.Fatalf("get saved user: %v", err)
	}
	if saved != dummyUserDetail {
		t.Fatalf("saved user = %+v, expected %+v", saved, dummyUserDetail)
	}
}

func assertStatus(expected int, received int, t testing.TB) {
	t.Helper()
	if received != expected {
		t.Errorf("status = %d, expected %d", received, expected)
	}
}

func assertJSONResponse[T any](expected T, body *bytes.Buffer, t testing.TB) {
	t.Helper()
	var received T
	if err := json.Unmarshal(body.Bytes(), &received); err != nil {
		t.Fatalf("decode response %q: %v", body.String(), err)
	}
	if !reflect.DeepEqual(expected, received) {
		t.Errorf("response = %+v, expected %+v", received, expected)
	}
}

func TestCreateUserWithExistingEmail(t *testing.T) {
	existing := User{ID: "1", Name: "Ada", Email: "ada@example.com"}
	duplicate := User{ID: "2", Name: "Grace", Email: "ada@example.com"}

	store := NewStubUserStore(existing)
	handler := NewUserHandler(store)

	body, err := json.Marshal(duplicate)
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/user", bytes.NewReader(body))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertStatus(http.StatusConflict, response.Code, t)

	if _, err := store.GetUser(duplicate.ID); !errors.Is(err, ErrorNotFound) {
		t.Fatalf("duplicate email was stored: err = %v", err)
	}
}
