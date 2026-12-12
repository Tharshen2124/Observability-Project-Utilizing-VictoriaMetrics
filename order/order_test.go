package order

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"tharshen2124/observability-project/internal/assert"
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
		handler := NewOrderHandler(NewStubOrderStore(expected))
		request := httptest.NewRequest(http.MethodGet, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusOK, response.Code, t)
		assert.JSONResponse(expected, response.Body, t)
	})

	t.Run("returns 404 for an order that does not exist", func(t *testing.T) {
		handler := NewOrderHandler(NewStubOrderStore())
		request := httptest.NewRequest(http.MethodGet, "/order/1", nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		assert.Status(http.StatusNotFound, response.Code, t)
	})
}
