package product

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type DbStore struct {
	db *gorm.DB
}

func NewPostgresProductStore(db *gorm.DB) *DbStore {
	return &DbStore{db: db}
}

func (s *DbStore) GetProduct(id string) (Product, error) {
	var product Product
	err := s.db.First(&product, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrorNotFound
	}
	return product, err
}

func (s *DbStore) CreateProduct(product Product) error {
	err := s.db.Create(&product).Error
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" && pgError.ConstraintName == "products_pkey" {
		return ErrIDTaken
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrIDTaken
	}
	return err
}

func (s *DbStore) UpdateProduct(product Product) error {
	return s.db.Save(&product).Error
}

func (s *DbStore) DeleteProduct(id string) error {
	result := s.db.Delete(&Product{}, "id = ?", id)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrorNotFound
	}
	return result.Error
}

var _ ProductStore = (*DbStore)(nil)
