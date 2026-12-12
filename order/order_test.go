package order

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"tharshen2124/observability-project/internal/assert"
	"tharshen2124/observability-project/product"
)

func TestGetOrder(t *testing.T) {
	t.Run("returns the order with its items", func(t *testing.T) {
		expected := Order{
			ID:     "1",
			UserID: "u1",
			Items: []OrderItem{
				{ID: "i1", OrderID: "1", ProductID: "p1", Quantity: 2, UnitPrice: 2.5},
				{ID: "i2", OrderID: "1", ProductID: "p2", Quantity: 1, UnitPrice: 10},
			},
			TotalAmount: 15,
			Status:      OrderStatusPending,
		}
		handler := NewOrderHandler(NewStubOrderStore(expected), product.NewStubProductStore())
		request := httptest.NewRequest(http.MethodGet, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
	})

	t.Run("returns 404 for an order that does not exist", func(t *testing.T) {
		handler := NewOrderHandler(NewStubOrderStore(), product.NewStubProductStore())
		request := httptest.NewRequest(http.MethodGet, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNotFound, response.Code, t)
	})
}

func TestCreateOrder(t *testing.T) {
	products := func() *product.StubProductStore {
		return product.NewStubProductStore(
			product.Product{ID: "p1", Name: "Pen", Price: 2.5, Stock: 10},
			product.Product{ID: "p2", Name: "Book", Price: 10, Stock: 5},
		)
	}

	t.Run("creates a pending order with product prices and the total", func(t *testing.T) {
		store := NewStubOrderStore()
		handler := NewOrderHandler(store, products())
		body := `{"id":"1","user_id":"u1","items":[{"product_id":"p1","quantity":2},{"product_id":"p2","quantity":1}]}`
		request := httptest.NewRequest(http.MethodPost, "/order", strings.NewReader(body))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusCreated, response.Code, t)
		assert.JSONResponse(map[string]string{"message": "Successfully created order"}, response.Body, t)
		expected := Order{
			ID:     "1",
			UserID: "u1",
			Items: []OrderItem{
				{ID: "1-1", OrderID: "1", ProductID: "p1", Quantity: 2, UnitPrice: 2.5},
				{ID: "1-2", OrderID: "1", ProductID: "p2", Quantity: 1, UnitPrice: 10},
			},
			TotalAmount: 15,
			Status:      OrderStatusPending,
		}
		saved, err := store.GetOrder("1")
		if err != nil {
			t.Fatalf("get saved order: %v", err)
		}
		if !reflect.DeepEqual(saved, expected) {
			t.Fatalf("saved order = %+v, expected %+v", saved, expected)
		}
	})

	for name, body := range map[string]string{
		"no user id":         `{"id":"1","items":[{"product_id":"p1","quantity":1}]}`,
		"no items":           `{"id":"1","user_id":"u1","items":[]}`,
		"a quantity below 1": `{"id":"1","user_id":"u1","items":[{"product_id":"p1","quantity":0}]}`,
		"a missing product":  `{"id":"1","user_id":"u1","items":[{"product_id":"nope","quantity":1}]}`,
	} {
		t.Run("returns 400 for an order with "+name, func(t *testing.T) {
			handler := NewOrderHandler(NewStubOrderStore(), products())
			request := httptest.NewRequest(http.MethodPost, "/order", strings.NewReader(body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			assert.Status(http.StatusBadRequest, response.Code, t)
		})
	}

	t.Run("returns 409 for a quantity more than the product stock", func(t *testing.T) {
		store := NewStubOrderStore()
		handler := NewOrderHandler(store, products())
		body := `{"id":"1","user_id":"u1","items":[{"product_id":"p2","quantity":6}]}`
		request := httptest.NewRequest(http.MethodPost, "/order", strings.NewReader(body))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusConflict, response.Code, t)
		if _, err := store.GetOrder("1"); !errors.Is(err, ErrorNotFound) {
			t.Fatalf("order was saved, expected no order")
		}
	})
}

func TestConfirmOrder(t *testing.T) {
	pendingOrder := func(quantity int) Order {
		return Order{
			ID:          "1",
			UserID:      "u1",
			Items:       []OrderItem{{ID: "1-1", OrderID: "1", ProductID: "p1", Quantity: quantity, UnitPrice: 2.5}},
			TotalAmount: 2.5 * float64(quantity),
			Status:      OrderStatusPending,
		}
	}
	products := func() *product.StubProductStore {
		return product.NewStubProductStore(product.Product{ID: "p1", Name: "Pen", Price: 2.5, Stock: 3})
	}

	t.Run("confirms a pending order", func(t *testing.T) {
		store := NewStubOrderStore(pendingOrder(2))
		handler := NewOrderHandler(store, products())
		request := httptest.NewRequest(http.MethodPost, "/order/1/confirm", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		expected := pendingOrder(2)
		expected.Status = OrderStatusCompleted
		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
		saved, _ := store.GetOrder("1")
		if saved.Status != OrderStatusCompleted {
			t.Fatalf("saved status = %q, expected %q", saved.Status, OrderStatusCompleted)
		}
	})

	t.Run("returns 404 for an order that does not exist", func(t *testing.T) {
		handler := NewOrderHandler(NewStubOrderStore(), products())
		request := httptest.NewRequest(http.MethodPost, "/order/1/confirm", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNotFound, response.Code, t)
	})

	t.Run("returns 409 for an order that is not pending", func(t *testing.T) {
		completed := pendingOrder(1)
		completed.Status = OrderStatusCompleted
		handler := NewOrderHandler(NewStubOrderStore(completed), products())
		request := httptest.NewRequest(http.MethodPost, "/order/1/confirm", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusConflict, response.Code, t)
	})

	t.Run("returns 409 when a product does not have sufficient stock", func(t *testing.T) {
		store := NewStubOrderStore(pendingOrder(4))
		handler := NewOrderHandler(store, products())
		request := httptest.NewRequest(http.MethodPost, "/order/1/confirm", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusConflict, response.Code, t)
		saved, _ := store.GetOrder("1")
		if saved.Status != OrderStatusPending {
			t.Fatalf("saved status = %q, expected %q", saved.Status, OrderStatusPending)
		}
	})
}

func TestDeleteOrder(t *testing.T) {
	t.Run("deletes a pending order", func(t *testing.T) {
		store := NewStubOrderStore(Order{ID: "1", UserID: "u1", Status: OrderStatusPending})
		handler := NewOrderHandler(store, product.NewStubProductStore())
		request := httptest.NewRequest(http.MethodDelete, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNoContent, response.Code, t)
		if _, err := store.GetOrder("1"); !errors.Is(err, ErrorNotFound) {
			t.Fatalf("order still exists, expected it deleted")
		}
	})

	t.Run("returns 404 for an order that does not exist", func(t *testing.T) {
		handler := NewOrderHandler(NewStubOrderStore(), product.NewStubProductStore())
		request := httptest.NewRequest(http.MethodDelete, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNotFound, response.Code, t)
	})

	t.Run("returns 409 for an order that is not pending", func(t *testing.T) {
		store := NewStubOrderStore(Order{ID: "1", UserID: "u1", Status: OrderStatusCompleted})
		handler := NewOrderHandler(store, product.NewStubProductStore())
		request := httptest.NewRequest(http.MethodDelete, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusConflict, response.Code, t)
		if _, err := store.GetOrder("1"); err != nil {
			t.Fatalf("order was deleted, expected it kept")
		}
	})
}
