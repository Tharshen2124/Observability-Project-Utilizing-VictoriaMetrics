package users

import (
	"errors"
	"time"
)

var ErrorNotFound = errors.New("user not found")
var ErrEmailTaken = errors.New("email already taken")
var ErrIDTaken = errors.New("id already taken")

type UserStore interface {
	GetUser(id string) (User, error)
	CreateUser(user User) error
	UpdateUser(user User) error
	DeleteUser(id string) error
}

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
