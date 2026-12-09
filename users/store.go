package users

import (
	"errors"
	"time"
)

var ErrorNotFound = errors.New("user not found")

type UserStore interface {
	GetUser(id string) (User, error)
}

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
