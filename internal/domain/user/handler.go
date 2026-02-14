package user

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/labstack/echo/v5"
)

type UserHandler struct {
	userService UserService
}

func NewUserHandler(userService UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// @Tags users
// @Router /api/users/me [get]
// @Success 200 {object} UserResponseDto
func (h *UserHandler) GetMe(ctx *echo.Context) error {
	userClaims := ctx.Get("user_claims").(*jwt.JwtClaims)

	fmt.Printf("user claims: %v\n", userClaims)

	user, err := h.userService.GetById(context.Background(), userClaims.UserId)

	if err != nil {
		fmt.Println(err)
		return http_errors.InternalServerError(ctx)
	}

	return ctx.JSON(http.StatusOK, UserResponseDto{
		Id:        user.Id.String(),
		Email:     user.Email,
		Username:  user.Username,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	})

}
