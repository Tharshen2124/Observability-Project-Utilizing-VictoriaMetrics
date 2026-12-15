package users

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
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
	err := s.db.Create(&user).Error
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" {
		if pgError.ConstraintName == "users_pkey" {
			return ErrIDTaken
		}
		return ErrEmailTaken
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrEmailTaken
	}
	return err
}

func (s *DbStore) UpdateUser(user User) error {
	return s.db.Save(&user).Error
}

func (s *DbStore) DeleteUser(id string) error {
	result := s.db.Delete(&User{}, "id = ?", id)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrorNotFound
	}
	return result.Error
}

var _ UserStore = (*DbStore)(nil)
