package product

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
)

func NewProductHandler(store ProductStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /product/{id}", func(w http.ResponseWriter, r *http.Request) {
		product, err := store.GetProduct(r.PathValue("id"))
		if errors.Is(err, ErrorNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(product); err != nil {
			return
		}
	})

	mux.HandleFunc("POST /product", func(w http.ResponseWriter, r *http.Request) {
		var product Product
		if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if product.Name == "" || product.Price < 0 || product.Stock < 0 {
			http.Error(w, "name is required and price and stock must not be negative", http.StatusBadRequest)
			return
		}
		if product.ID == "" {
			product.ID = rand.Text()
		}
		err := store.CreateProduct(product)
		if errors.Is(err, ErrIDTaken) {
			http.Error(w, "id already taken", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(map[string]string{"id": product.ID, "message": "Successfully created product"}); err != nil {
			return
		}
	})

	mux.HandleFunc("PATCH /product/{id}", func(w http.ResponseWriter, r *http.Request) {
		product, err := store.GetProduct(r.PathValue("id"))
		if errors.Is(err, ErrorNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		product.ID = r.PathValue("id")
		if err := store.UpdateProduct(product); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(product); err != nil {
			return
		}
	})

	mux.HandleFunc("DELETE /product/{id}", func(w http.ResponseWriter, r *http.Request) {
		err := store.DeleteProduct(r.PathValue("id"))
		if errors.Is(err, ErrorNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
