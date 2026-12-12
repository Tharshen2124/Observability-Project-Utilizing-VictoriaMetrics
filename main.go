package main

import (
	"log"
	"net/http"

	"tharshen2124/observability-project/order"
	"tharshen2124/observability-project/product"
	"tharshen2124/observability-project/user"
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

	userHandler := users.NewUserHandler(users.NewPostgresUserStore(db))
	productStore := product.NewPostgresProductStore(db)
	productHandler := product.NewProductHandler(productStore)
	orderHandler := order.NewOrderHandler(order.NewPostgresOrderStore(db), productStore)

	mux := http.NewServeMux()
	mux.Handle("/user", userHandler)
	mux.Handle("/user/", userHandler)
	mux.Handle("/product", productHandler)
	mux.Handle("/product/", productHandler)
	mux.Handle("/order", orderHandler)
	mux.Handle("/order/", orderHandler)
	log.Fatal(http.ListenAndServe(":8000", mux))
}
