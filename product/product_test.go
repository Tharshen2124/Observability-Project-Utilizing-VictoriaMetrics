package product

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

func TestGetProduct(t *testing.T) {
	t.Run("returns the product", func(t *testing.T) {
		expected := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10}
		handler := NewProductHandler(NewStubProductStore(expected))
		request := httptest.NewRequest(http.MethodGet, "/product/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
	})

	t.Run("returns 404 for a product that does not exist", func(t *testing.T) {
		handler := NewProductHandler(NewStubProductStore())
		request := httptest.NewRequest(http.MethodGet, "/product/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNotFound, response.Code, t)
	})
}

func TestCreateProduct(t *testing.T) {
	t.Run("creates the product", func(t *testing.T) {
		dummyProduct := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10}
		expected := map[string]string{
			"id":      "1",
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

		assert.Status(http.StatusCreated, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)

		saved, err := store.GetProduct("1")
		if err != nil {
			t.Fatalf("get saved product: %v", err)
		}
		if saved != dummyProduct {
			t.Fatalf("saved product = %+v, expected %+v", saved, dummyProduct)
		}
	})

	t.Run("creates products with generated ids when the request has no id", func(t *testing.T) {
		store := NewStubProductStore()
		handler := NewProductHandler(store)
		ids := make([]string, 2)
		bodies := []string{
			`{"name":"Pen","description":"Blue ink","price":2.5,"stock":10}`,
			`{"name":"Book","description":"Paper","price":5,"stock":3}`,
		}

		for i, body := range bodies {
			request := httptest.NewRequest(http.MethodPost, "/product", strings.NewReader(body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			assert.Status(http.StatusCreated, response.Code, t)
			var created struct {
				ID string `json:"id"`
			}
			if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if created.ID == "" {
				t.Fatal("response id is empty")
			}
			if _, err := store.GetProduct(created.ID); err != nil {
				t.Fatalf("get saved product: %v", err)
			}
			ids[i] = created.ID
		}

		if ids[0] == ids[1] {
			t.Fatalf("generated ids are equal: %q", ids[0])
		}
	})

	t.Run("returns 409 for an id that already exists", func(t *testing.T) {
		existing := Product{ID: "1", Name: "Pen", Description: "Blue ink", Price: 2.5, Stock: 10}
		store := NewStubProductStore(existing)
		handler := NewProductHandler(store)
		request := httptest.NewRequest(http.MethodPost, "/product", strings.NewReader(`{"id":"1","name":"Book","description":"Paper","price":5,"stock":3}`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusConflict, response.Code, t)
		if got := response.Body.String(); got != "id already taken\n" {
			t.Fatalf("response body = %q, expected %q", got, "id already taken\n")
		}
		saved, err := store.GetProduct(existing.ID)
		if err != nil {
			t.Fatalf("get existing product: %v", err)
		}
		if saved != existing {
			t.Fatalf("saved product = %+v, expected %+v", saved, existing)
		}
	})

	t.Run("distinguishes Postgres duplicate product ids", testCreateProductDuplicateKeys)

	for name, body := range map[string]string{
		"no name":        `{"id":"1","price":2.5,"stock":10}`,
		"negative price": `{"id":"1","name":"Pen","price":-1,"stock":10}`,
		"negative stock": `{"id":"1","name":"Pen","price":2.5,"stock":-1}`,
	} {
		t.Run("returns 400 for a product with "+name, func(t *testing.T) {
			handler := NewProductHandler(NewStubProductStore())
			request := httptest.NewRequest(http.MethodPost, "/product", strings.NewReader(body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			assert.Status(http.StatusBadRequest, response.Code, t)
		})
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
		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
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

		assert.Status(http.StatusNotFound, response.Code, t)
	})

	t.Run("returns 400 for invalid JSON", func(t *testing.T) {
		handler := NewProductHandler(NewStubProductStore(Product{ID: "1"}))
		request := httptest.NewRequest(http.MethodPatch, "/product/1", strings.NewReader(`{`))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusBadRequest, response.Code, t)
	})
}

func TestDeleteProduct(t *testing.T) {
	t.Run("deletes the product", func(t *testing.T) {
		store := NewStubProductStore(Product{ID: "1", Name: "Pen"})
		handler := NewProductHandler(store)
		request := httptest.NewRequest(http.MethodDelete, "/product/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNoContent, response.Code, t)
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

		assert.Status(http.StatusNotFound, response.Code, t)
	})
}
