package auth

import (
	"context"

	"github.com/dima5513/posts-blog/internal/domain/user"
	"github.com/dima5513/posts-blog/pkg/jwt"
	password_hash "github.com/dima5513/posts-blog/pkg/password-hash"
)

type authService struct {
	userRepository      user.UserRepository
	passwordHashService password_hash.PasswordHashService
	jwtService          jwt.JwtService
}

func NewAuthService(userRepository user.UserRepository, passwordHashService password_hash.PasswordHashService, jwtService jwt.JwtService) AuthService {
	return &authService{userRepository: userRepository, passwordHashService: passwordHashService, jwtService: jwtService}
}

func (a *authService) Login(ctx context.Context, email, password string) (map[string]string, error) {

	u, err := a.userRepository.GetByEmail(ctx, email)

	if err != nil {
		return nil, err
	}

	isCorrect, err := a.passwordHashService.VerifyPassword(u.HashPassword, password)

	if err != nil || !isCorrect {
		return nil, InvalidPassword
	}

	accessToken, _ := a.jwtService.GenerateAccessToken(u.Id.String(), u.Username, u.Email)
	refreshToken, _ := a.jwtService.GenerateRefreshToken(u.Id.String(), u.Username, u.Email)

	return map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil

}

func (a *authService) Register(ctx context.Context, email, username, password string) (*user.User, error) {

	hashPassword, err := a.passwordHashService.HashPassword(password)

	if err != nil {
		return nil, err
	}

	user, err := a.userRepository.Create(ctx, user.CreateUserFields{
		Username:     username,
		Email:        email,
		HashPassword: hashPassword,
	})

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (a *authService) RefreshToken(ctx context.Context, userId, email, username string) (map[string]string, error) {

	accessToken, _ := a.jwtService.GenerateAccessToken(userId, username, email)
	refreshToken, _ := a.jwtService.GenerateRefreshToken(userId, username, email)

	return map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil
}
