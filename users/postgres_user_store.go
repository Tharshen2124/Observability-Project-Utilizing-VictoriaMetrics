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

func (s *DbStore) CreateUser(user User) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// One lock per email serialises concurrent creates for the same address,
		// so two requests cannot both find the email free.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", user.Email).Error; err != nil {
			return err
		}

		var count int64
		if err := tx.Model(&User{}).Where("email = ?", user.Email).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrDuplicateEmail
		}

		return tx.Create(&user).Error
	})
}

var _ UserStore = (*DbStore)(nil)
