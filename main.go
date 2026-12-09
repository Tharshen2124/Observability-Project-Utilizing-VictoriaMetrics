package main

import (
	"log"
	"net/http"
)

func main() {
	dsn, err := requireEnv("DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	store := NewPostgresUserStore(db)
	log.Fatal(http.ListenAndServe(":8000", NewUserHandler(store)))
}
