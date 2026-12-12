package users

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tharshen2124/observability-project/internal/assert"
)

func TestGetUser(t *testing.T) {
	t.Run("returns the user", func(t *testing.T) {
		expected := User{ID: "1", Name: "Ada", Email: "ada@example.com"}
		handler := NewUserHandler(NewStubUserStore(expected))
		request := httptest.NewRequest(http.MethodGet, "/user/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
	})

	t.Run("returns 404 for a user that does not exist", func(t *testing.T) {
		handler := NewUserHandler(NewStubUserStore())
		request := httptest.NewRequest(http.MethodGet, "/user/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNotFound, response.Code, t)
	})
}

func TestCreateUser(t *testing.T) {
	t.Run("creates the user", func(t *testing.T) {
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

		assert.Status(http.StatusCreated, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)

		saved, err := store.GetUser("1")

		if err != nil {
			t.Fatalf("get saved user: %v", err)
		}
		if saved != dummyUserDetail {
			t.Fatalf("saved user = %+v, expected %+v", saved, dummyUserDetail)
		}
	})

	for edgeCaseName, body := range map[string]string{
		"no name":  `{"id":"1","email":"joe@gmail.com"}`,
		"no email": `{"id":"1","name":"joe"}`,
	} {
		t.Run("returns 400 for a user with "+edgeCaseName, func(t *testing.T) {
			handler := NewUserHandler(NewStubUserStore())
			request := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			assert.Status(http.StatusBadRequest, response.Code, t)
		})
	}

	t.Run("returns 409 for an email that already exists", func(t *testing.T) {
		handler := NewUserHandler(NewStubUserStore(User{ID: "1", Name: "joe", Email: "joe@gmail.com"}))
		request := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(`{"id":"2","name":"jo","email":"joe@gmail.com"}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusConflict, response.Code, t)
	})
}

func TestUpdateUser(t *testing.T) {
	t.Run("updates only the fields in the request", func(t *testing.T) {
		store := NewStubUserStore(User{ID: "1", Name: "joe", Email: "joe@gmail.com"})
		handler := NewUserHandler(store)
		request := httptest.NewRequest(http.MethodPatch, "/user/1", strings.NewReader(`{"name":"ada"}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		expected := User{ID: "1", Name: "ada", Email: "joe@gmail.com"}
		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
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

		assert.Status(http.StatusNotFound, response.Code, t)
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		handler := NewUserHandler(NewStubUserStore(User{ID: "1"}))
		request := httptest.NewRequest(http.MethodPatch, "/user/1", strings.NewReader(`{`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusBadRequest, response.Code, t)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Run("deletes the user", func(t *testing.T) {
		store := NewStubUserStore(User{ID: "1", Name: "joe", Email: "joe@gmail.com"})
		handler := NewUserHandler(store)
		request := httptest.NewRequest(http.MethodDelete, "/user/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNoContent, response.Code, t)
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

		assert.Status(http.StatusNotFound, response.Code, t)
	})
}
