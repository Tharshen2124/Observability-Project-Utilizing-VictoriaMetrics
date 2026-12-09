package users

import (
	"errors"

	"gorm.io/gorm"
)

type DbStore struct {
	db *gorm.DB
}

func NewPostgresUserStore(db *gorm.DB) *DbStore {
	return &DbStore{db: db}
}

func (s *DbStore) GetUser(id string) (User, error) {
	var user User
	err := s.db.First(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrorNotFound
	}
	return user, err
}

var _ UserStore = (*DbStore)(nil)
