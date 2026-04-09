package user

import "errors"

var ErrNotFound = errors.New("user not found")
var ErrInvalidID = errors.New("id is required")
var ErrInvalidUsername = errors.New("username is required")
var ErrInvalidEmail = errors.New("email is required")
var ErrEmailAlreadyExists = errors.New("email already exists")
var ErrInvalidPassword = errors.New("password is required")
var ErrInvalidRole = errors.New("role is required")
var ErrHashPassword = errors.New("failed to hash password")
