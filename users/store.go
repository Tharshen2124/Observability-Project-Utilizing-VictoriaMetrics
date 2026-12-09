package users

import (
	"errors"
	"time"
)

var ErrorNotFound = errors.New("user not found")
var ErrInvalidData = errors.New("Invalid data")

// ErrDuplicateEmail is returned when a user is created with an email that
// already belongs to another user.
var ErrDuplicateEmail = errors.New("duplicate email")

type UserStore interface {
	GetUser(id string) (User, error)
	CreateUser(user User) error
}

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
