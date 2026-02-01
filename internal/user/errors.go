package user

import "errors"

var (
	ErrEmailAlreadyExist    = errors.New("email already exists")
	ErrUsernameAlreadyExist = errors.New("username already exists")
	ErrNotFound             = errors.New("user not found")
)
