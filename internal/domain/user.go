package domain

import "errors"

var (
	ErrUserExist         = errors.New("user already exists")
	ErrInvalidCredential = errors.New("invalid credentials")
	ErrNotFound          = errors.New("not found")
	ErrUnavailable       = errors.New("service unavailable") // например БД недоступна
)

type AuthUser struct {
	Login    string
	Password string
}