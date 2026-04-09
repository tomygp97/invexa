package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        string
	Username  string
	Email     string
	Password  string
	Role      UserRole
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

func NewUser(username, email, password string, role UserRole) (*User, error) {
	switch {
	case username == "":
		return nil, ErrInvalidUsername
	case email == "":
		return nil, ErrInvalidEmail
	case password == "":
		return nil, ErrInvalidPassword
	case role == "":
		return nil, ErrInvalidRole
	}
	return &User{
		ID:        uuid.New().String(),
		Username:  username,
		Email:     email,
		Password:  password,
		Role:      role,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: nil,
	}, nil
}

func (u *User) Update(username, email string, role UserRole) error {
	switch {
	case username == "":
		return ErrInvalidUsername
	case email == "":
		return ErrInvalidEmail
	case role == "":
		return ErrInvalidRole
	}
	u.Username = username
	u.Email = email
	u.Role = role
	u.UpdatedAt = time.Now().UTC()
	return nil
}
