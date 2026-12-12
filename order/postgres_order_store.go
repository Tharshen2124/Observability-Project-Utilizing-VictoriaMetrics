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

var _ OrderStore = (*DbStore)(nil)
