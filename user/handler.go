package users

import (
	"crypto/rand"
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

	mux.HandleFunc("POST /user", func(w http.ResponseWriter, r *http.Request) {
		var user User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if user.Name == "" || user.Email == "" {
			http.Error(w, "name and email are required", http.StatusBadRequest)
			return
		}
		if user.ID == "" {
			user.ID = rand.Text()
		}
		err := store.CreateUser(user)
		if errors.Is(err, ErrEmailTaken) {
			http.Error(w, "email already taken", http.StatusConflict)
			return
		}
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
		if err := json.NewEncoder(w).Encode(map[string]string{"id": user.ID, "message": "Successfully created user"}); err != nil {
			return
		}
	})

	mux.HandleFunc("PATCH /user/{id}", func(w http.ResponseWriter, r *http.Request) {
		user, err := store.GetUser(r.PathValue("id"))
		if errors.Is(err, ErrorNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		user.ID = r.PathValue("id")
		if err := store.UpdateUser(user); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(user); err != nil {
			return
		}
	})

	mux.HandleFunc("DELETE /user/{id}", func(w http.ResponseWriter, r *http.Request) {
		err := store.DeleteUser(r.PathValue("id"))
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
