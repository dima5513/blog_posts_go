package auth

import (
	"github.com/dima5513/posts-blog/internal/domain/user"
	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/dima5513/posts-blog/internal/shared/middleware"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/dima5513/posts-blog/pkg/jwt"
	password_hash "github.com/dima5513/posts-blog/pkg/password-hash"
	"github.com/labstack/echo/v5"
)

func AddRoutes(group *echo.Group) {

	db := database.GetDatabase()

	passwordHashService := password_hash.NewPasswordHashService()

	jwtService := jwt.NewJwtService(
		config.EnvConfig.Jwt.AccessTokenSecretKey,
		config.EnvConfig.Jwt.RefreshTokenSecretKey,
		config.EnvConfig.Jwt.AccessTokenExpiresHours,
		config.EnvConfig.Jwt.RefreshTokenExpiresDays)

	userRepository := user.NewUserRepository(db)

	authService := NewAuthService(userRepository, passwordHashService, jwtService)

	authHandler := NewAuthHandler(authService)

	group.POST("/register", authHandler.Register, middleware.ValidateDto[RegisterRequestDto])
	group.POST("/login", authHandler.Login, middleware.ValidateDto[LoginRequestDto])
}
