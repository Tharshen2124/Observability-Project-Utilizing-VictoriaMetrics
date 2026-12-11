package product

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

func TestGetProduct(t *testing.T) {
	t.Run("returns the product", func(t *testing.T) {
		expected := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10}
		handler := NewProductHandler(NewStubProductStore(expected))
		request := httptest.NewRequest(http.MethodGet, "/product/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusOK, response.Code, t)
		assertJSONResponse(expected, response.Body, t)
	})

	t.Run("returns 404 for a product that does not exist", func(t *testing.T) {
		handler := NewProductHandler(NewStubProductStore())
		request := httptest.NewRequest(http.MethodGet, "/product/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusNotFound, response.Code, t)
	})
}

func TestCreateProduct(t *testing.T) {
	dummyProduct := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10}
	expected := map[string]string{
		"message": "Successfully created product",
	}

	body, err := json.Marshal(dummyProduct)
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}

	store := NewStubProductStore()
	handler := NewProductHandler(store)
	request := httptest.NewRequest(http.MethodPost, "/product", bytes.NewReader(body))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertStatus(http.StatusCreated, response.Code, t)
	assertJSONResponse(expected, response.Body, t)

	saved, err := store.GetProduct("1")
	if err != nil {
		t.Fatalf("get saved product: %v", err)
	}
	if saved != dummyProduct {
		t.Fatalf("saved product = %+v, expected %+v", saved, dummyProduct)
	}
}

func TestUpdateProduct(t *testing.T) {
	t.Run("updates only the fields in the request", func(t *testing.T) {
		store := NewStubProductStore(Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10})
		handler := NewProductHandler(store)
		request := httptest.NewRequest(http.MethodPatch, "/product/1", strings.NewReader(`{"price":3,"stock":4}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		expected := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 3, Stock: 4}
		assertStatus(http.StatusOK, response.Code, t)
		assertJSONResponse(expected, response.Body, t)
		received, _ := store.GetProduct("1")

		if received != expected {
			t.Fatalf("saved product = %+v, expected %+v", received, expected)
		}
	})

	t.Run("returns 404 for a product that does not exist", func(t *testing.T) {
		handler := NewProductHandler(NewStubProductStore())
		request := httptest.NewRequest(http.MethodPatch, "/product/1", strings.NewReader(`{"name":"Pen"}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusNotFound, response.Code, t)
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		handler := NewProductHandler(NewStubProductStore(Product{ID: "1"}))
		request := httptest.NewRequest(http.MethodPatch, "/product/1", strings.NewReader(`{`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusBadRequest, response.Code, t)
	})
}

func TestDeleteProduct(t *testing.T) {
	t.Run("deletes the product", func(t *testing.T) {
		store := NewStubProductStore(Product{ID: "1", Name: "Pen"})
		handler := NewProductHandler(store)
		request := httptest.NewRequest(http.MethodDelete, "/product/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assertStatus(http.StatusNoContent, response.Code, t)
		_, err := store.GetProduct("1")

		if !errors.Is(err, ErrorNotFound) {
			t.Fatalf("get deleted product: err = %v, expected %v", err, ErrorNotFound)
		}
	})

	t.Run("returns 404 for a product that does not exist", func(t *testing.T) {
		handler := NewProductHandler(NewStubProductStore())
		request := httptest.NewRequest(http.MethodDelete, "/product/1", nil)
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
