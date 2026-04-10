package post

import (
	"github.com/dima5513/posts-blog/internal/shared/middleware"
	"github.com/dima5513/posts-blog/pkg/database"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/labstack/echo/v5"
)

func AddRoutes(group *echo.Group, jwtService jwt.JwtService) {

	db := database.GetDatabase()

	pr := NewPostRepository(db.Pool)

	ps := NewPostService(pr)

	ph := NewPostHandler(ps)

	group.GET("", ph.GetAll)
	group.GET("/:id", ph.GetById)
	group.POST("", ph.Create, middleware.AuthAccessGuard(jwtService), middleware.ValidateDto[CreatePostRequestDto])
	group.PATCH("/:id", ph.UpdateById, middleware.AuthAccessGuard(jwtService), middleware.ValidateDto[UpdatePostRequestDto], middleware.CheckOwner(ps.GetOwnerById))
	group.DELETE("/:id", ph.DeleteById, middleware.AuthAccessGuard(jwtService), middleware.CheckOwner(ps.GetOwnerById))
}
