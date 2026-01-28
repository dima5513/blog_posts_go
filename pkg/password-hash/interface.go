package password_hash

type PasswordHashService interface {
	HashPassword(password string) (string, error)
	VerifyPassword(hashPassword, password string) (bool, error)
}
