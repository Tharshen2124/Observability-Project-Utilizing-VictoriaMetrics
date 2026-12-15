package product

import (
	"errors"
	"time"
)

var ErrorNotFound = errors.New("product not found")
var ErrIDTaken = errors.New("id already taken")

type ProductStore interface {
	GetProduct(id string) (Product, error)
	CreateProduct(product Product) error
	UpdateProduct(product Product) error
	DeleteProduct(id string) error
}

type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
}
