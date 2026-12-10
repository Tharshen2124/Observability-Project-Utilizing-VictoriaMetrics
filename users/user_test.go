package users

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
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

func TestUpdateUser(t *testing.T) {
	t.Run("updates only the fields in the request", func(t *testing.T) {
		store := NewStubUserStore(User{ID: "1", Name: "joe", Email: "joe@gmail.com"})
		handler := NewUserHandler(store)
		request := httptest.NewRequest(http.MethodPatch, "/user/1", strings.NewReader(`{"name":"ada"}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		expected := User{ID: "1", Name: "ada", Email: "joe@gmail.com"}
		assertStatus(http.StatusOK, response.Code, t)
		assertJSONResponse(expected, response.Body, t)
		received, _ := store.GetUser("1")
		
		if received != expected {
			t.Fatalf("saved user = %+v, expected %+v", received, expected)
		}
	})

	t.Run("returns 404 for a user that does not exist", func(t *testing.T) {
		handler := NewUserHandler(NewStubUserStore())
		request := httptest.NewRequest(http.MethodPatch, "/user/1", strings.NewReader(`{"name":"ada"}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusNotFound, response.Code, t)
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		handler := NewUserHandler(NewStubUserStore(User{ID: "1"}))
		request := httptest.NewRequest(http.MethodPatch, "/user/1", strings.NewReader(`{`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusBadRequest, response.Code, t)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Run("deletes the user", func(t *testing.T) {
		store := NewStubUserStore(User{ID: "1", Name: "joe", Email: "joe@gmail.com"})
		handler := NewUserHandler(store)
		request := httptest.NewRequest(http.MethodDelete, "/user/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusNoContent, response.Code, t)
		_, err := store.GetUser("1")
		
		if !errors.Is(err, ErrorNotFound) {
			t.Fatalf("get deleted user: err = %v, expected %v", err, ErrorNotFound)
		}
	})

	t.Run("returns 404 for a user that does not exist", func(t *testing.T) {
		handler := NewUserHandler(NewStubUserStore())
		request := httptest.NewRequest(http.MethodDelete, "/user/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusNotFound, response.Code, t)
	})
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
