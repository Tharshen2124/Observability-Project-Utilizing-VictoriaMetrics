package order

import (
	"encoding/json"
	"errors"
	"net/http"
)

func NewOrderHandler(store OrderStore) http.Handler {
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
	return mux
}
