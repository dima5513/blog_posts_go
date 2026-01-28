package password_hash

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type passwordHashService struct {
}

func NewPasswordHashService() PasswordHashService {
	return &passwordHashService{}
}

func (p *passwordHashService) HashPassword(password string) (string, error) {
	hashPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	return string(hashPasswordBytes), nil
}

func (p *passwordHashService) VerifyPassword(hashPassword, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))

	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}
