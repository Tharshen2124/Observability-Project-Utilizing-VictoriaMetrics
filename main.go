package main

import (
	"log"
	"net/http"

	"tharshen2124/observability-project/users"
)

func main() {
	dbURL, err := requireEnv("DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	db, err := openDB(dbURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	store := users.NewPostgresUserStore(db)
	log.Fatal(http.ListenAndServe(":8000", users.NewUserHandler(store)))
}
