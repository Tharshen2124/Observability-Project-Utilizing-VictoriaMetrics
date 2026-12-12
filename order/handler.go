package order

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"tharshen2124/observability-project/product"
)

func NewOrderHandler(store OrderStore, products ProductReader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /order/{id}", func(w http.ResponseWriter, r *http.Request) {
		order, err := store.GetOrder(r.PathValue("id"))
		if errors.Is(err, ErrorNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(order); err != nil {
			return
		}
	})

	mux.HandleFunc("POST /order", func(w http.ResponseWriter, r *http.Request) {
		var order Order
		if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if order.UserID == "" || len(order.Items) == 0 {
			http.Error(w, "user_id and at least one item are required", http.StatusBadRequest)
			return
		}

		order.Status = OrderStatusPending
		order.TotalAmount = 0
		for i := range order.Items {
			item := &order.Items[i]
			if item.Quantity < 1 {
				http.Error(w, "quantity must be at least 1", http.StatusBadRequest)
				return
			}
			product, ok := availableProduct(w, products, *item)
			if !ok {
				return
			}
			item.ID = fmt.Sprintf("%s-%d", order.ID, i+1)
			item.OrderID = order.ID
			item.UnitPrice = product.Price
			order.TotalAmount += product.Price * float64(item.Quantity)
		}

		if err := store.CreateOrder(order); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(map[string]string{"message": "Successfully created order"}); err != nil {
			return
		}
	})

	mux.HandleFunc("POST /order/{id}/confirm", func(w http.ResponseWriter, r *http.Request) {
		order, ok := pendingOrder(w, r, store)
		if !ok {
			return
		}
		for _, item := range order.Items {
			if _, ok := availableProduct(w, products, item); !ok {
				return
			}
		}

		err := store.ConfirmOrder(order)
		if errors.Is(err, ErrOrderNotPending) || errors.Is(err, ErrInsufficientStock) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		order.Status = OrderStatusCompleted

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(order); err != nil {
			return
		}
	})

	mux.HandleFunc("DELETE /order/{id}", func(w http.ResponseWriter, r *http.Request) {
		order, ok := pendingOrder(w, r, store)
		if !ok {
			return
		}
		if err := store.DeleteOrder(order.ID); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func pendingOrder(w http.ResponseWriter, r *http.Request, store OrderStore) (Order, bool) {
	order, err := store.GetOrder(r.PathValue("id"))
	if errors.Is(err, ErrorNotFound) {
		http.NotFound(w, r)
		return Order{}, false
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return Order{}, false
	}
	if order.Status != OrderStatusPending {
		http.Error(w, ErrOrderNotPending.Error(), http.StatusConflict)
		return Order{}, false
	}
	return order, true
}

func availableProduct(w http.ResponseWriter, products ProductReader, item OrderItem) (product.Product, bool) {
	found, err := products.GetProduct(item.ProductID)
	if errors.Is(err, product.ErrorNotFound) {
		http.Error(w, fmt.Sprintf("product %s does not exist", item.ProductID), http.StatusBadRequest)
		return product.Product{}, false
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return product.Product{}, false
	}
	if item.Quantity > found.Stock {
		http.Error(w, fmt.Sprintf("product %s does not have sufficient stock", item.ProductID), http.StatusConflict)
		return product.Product{}, false
	}
	return found, true
}
