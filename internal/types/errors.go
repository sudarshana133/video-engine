package types

import "errors"

var (
	ErrDuplicateEmail     = errors.New("user with this email already exisits")
	ErrDuplicateUsername  = errors.New("username is already taken")
	ErrInvalidCredentials = errors.New("invalid identifier or password")
)
