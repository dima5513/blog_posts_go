package user

import (
	"github.com/dima5513/posts-blog/internal/shared/middleware"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/labstack/echo/v5"
)

func AddRoutes(group *echo.Group, jwtService jwt.JwtService) {

	db := database.GetDatabase()

	ur := NewUserRepository(db.Pool)

	us := NewUserService(ur)

	uh := NewUserHandler(us)

	group.GET("/me", uh.GetMe, middleware.AuthAccessGuard(jwtService))
}
