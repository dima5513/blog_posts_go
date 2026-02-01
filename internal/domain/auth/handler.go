package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/dima5513/posts-blog/internal/domain/user"
	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/labstack/echo/v5"
)

type AuthHandler struct {
	authService AuthService
}

func NewAuthHandler(authService AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type RegisterRequestDto struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequestDto struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(ctx *echo.Context) error {

	var dto RegisterRequestDto

	if err := ctx.Bind(&dto); err != nil {
		return ctx.String(http.StatusBadRequest, "invalid json")
	}

	u, err := h.authService.Register(context.Background(), dto.Email, dto.Username, dto.Password)

	if err != nil {
		switch {
		case errors.Is(err, user.ErrEmailAlreadyExist):
			return ctx.String(http.StatusBadRequest, user.ErrEmailAlreadyExist.Error())
		case errors.Is(err, user.ErrUsernameAlreadyExist):
			return ctx.String(http.StatusBadRequest, user.ErrEmailAlreadyExist.Error())
		}
		fmt.Println(err)
		return ctx.String(http.StatusInternalServerError, "internal server error")
	}

	return ctx.JSON(http.StatusCreated, u)

}

func (h *AuthHandler) Login(ctx *echo.Context) error {
	var dto LoginRequestDto

	if err := ctx.Bind(&dto); err != nil {
		return ctx.String(http.StatusBadRequest, "invalid json")
	}

	tokensMap, err := h.authService.Login(context.Background(), dto.Email, dto.Password)

	if err != nil {
		switch {
		case errors.Is(err, user.ErrNotFound):
			return ctx.String(http.StatusNotFound, user.ErrNotFound.Error())
		case errors.Is(err, InvalidPassword):
			return ctx.String(http.StatusBadRequest, InvalidPassword.Error())
		}

		return ctx.String(http.StatusInternalServerError, "internal server error")
	}

	accessTokenCookie := &http.Cookie{
		Name:     "access_token",
		Value:    tokensMap["access_token"],
		Expires:  time.Now().Add(time.Hour * time.Duration(config.EnvConfig.Jwt.AccessTokenExpiresHours)),
		Secure:   true,
		HttpOnly: true,
		SameSite: 0,
	}

	refreshTokenCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    tokensMap["refresh_token"],
		Expires:  time.Now().Add(time.Hour * 24 * time.Duration(config.EnvConfig.Jwt.RefreshTokenExpiresDays)),
		Secure:   true,
		HttpOnly: true,
		SameSite: 0,
	}

	ctx.SetCookie(accessTokenCookie)
	ctx.SetCookie(refreshTokenCookie)

	return ctx.NoContent(http.StatusNoContent)
}
