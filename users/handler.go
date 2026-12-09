package users

import (
	"encoding/json"
	"errors"
	"net/http"
)

func NewUserHandler(store UserStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/{id}", func(w http.ResponseWriter, r *http.Request) {
		user, err := store.GetUser(r.PathValue("id"))
		if errors.Is(err, ErrorNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(user); err != nil {
			return
		}
	})
	return mux
}
