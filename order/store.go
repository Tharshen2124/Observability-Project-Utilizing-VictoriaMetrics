package order

import (
	"errors"
	"time"

	"tharshen2124/observability-project/product"
)

var ErrorNotFound = errors.New("order not found")
var ErrOrderNotPending = errors.New("order is not pending")
var ErrInsufficientStock = errors.New("insufficient stock")

type OrderStore interface {
	GetOrder(id string) (Order, error)
	CreateOrder(order Order) error
	ConfirmOrder(order Order) error
	DeleteOrder(id string) error
}

type ProductReader interface {
	GetProduct(id string) (product.Product, error)
}

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type OrderItem struct {
	ID        string  `json:"id"`
	OrderID   string  `json:"order_id"`
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type Order struct {
	ID          string      `json:"id"`
	UserID      string      `json:"user_id"`
	Items       []OrderItem `json:"items"`
	TotalAmount float64     `json:"total_amount"`
	Status      OrderStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
}
