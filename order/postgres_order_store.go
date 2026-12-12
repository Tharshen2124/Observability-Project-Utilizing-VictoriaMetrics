package order

import (
	"errors"

	"gorm.io/gorm"
)

type DbStore struct {
	db *gorm.DB
}

func NewPostgresOrderStore(db *gorm.DB) *DbStore {
	return &DbStore{db: db}
}

func (s *DbStore) GetOrder(id string) (Order, error) {
	var order Order
	err := s.db.Preload("Items").First(&order, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Order{}, ErrorNotFound
	}
	return order, err
}

func (s *DbStore) CreateOrder(order Order) error {
	return s.db.Create(&order).Error
}

func (s *DbStore) ConfirmOrder(order Order) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&Order{}).
			Where("id = ? AND status = ?", order.ID, OrderStatusPending).
			Update("status", OrderStatusCompleted)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrOrderNotPending
		}

		for _, item := range order.Items {
			result := tx.Exec(
				"UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?",
				item.Quantity, item.ProductID, item.Quantity,
			)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return ErrInsufficientStock
			}
		}
		return nil
	})
}

func (s *DbStore) DeleteOrder(id string) error {
	result := s.db.Delete(&Order{}, "id = ?", id)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrorNotFound
	}
	return result.Error
}

var _ OrderStore = (*DbStore)(nil)
