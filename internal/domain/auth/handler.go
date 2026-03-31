package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/dima5513/posts-blog/internal/domain/user"
	"github.com/dima5513/posts-blog/internal/shared/config"
	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/labstack/echo/v5"
)

type AuthHandler struct {
	authService AuthService
}

func NewAuthHandler(authService AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// @Param body body RegisterRequestDto true "User register data"
// @Tags auth
// @Router /api/auth/register [post]
// @Success 201
func (h *AuthHandler) Register(ctx *echo.Context) error {

	dto := ctx.Get("dto").(*RegisterRequestDto)

	_, err := h.authService.Register(context.Background(), dto.Email, dto.Username, dto.Password)

	if err != nil {
		switch {
		case errors.Is(err, user.ErrEmailAlreadyExist):
			return http_errors.BadRequest(ctx, user.ErrEmailAlreadyExist)
		case errors.Is(err, user.ErrUsernameAlreadyExist):
			return http_errors.BadRequest(ctx, user.ErrUsernameAlreadyExist)
		}
		return http_errors.InternalServerError(ctx)
	}

	return ctx.JSON(http.StatusCreated, nil)

}

// @Param body body LoginRequestDto true "User login data"
// @Tags auth
// @Router /api/auth/login [post]
// @Success 204
func (h *AuthHandler) Login(ctx *echo.Context) error {

	dto := ctx.Get("dto").(*LoginRequestDto)

	tokensMap, err := h.authService.Login(context.Background(), dto.Email, dto.Password)

	if err != nil {
		switch {
		case errors.Is(err, user.ErrNotFound):
			return http_errors.NotFound(ctx, user.ErrNotFound)
		case errors.Is(err, InvalidPassword):
			return http_errors.BadRequest(ctx, InvalidPassword)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	accessTokenCookie := &http.Cookie{
		Name:     "access_token",
		Value:    tokensMap["access_token"],
		Expires:  time.Now().Add(time.Hour * time.Duration(config.EnvConfig.Jwt.AccessTokenExpiresHours)),
		Path:     "/",
		Secure:   false,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	refreshTokenCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    tokensMap["refresh_token"],
		Expires:  time.Now().Add(time.Hour * 24 * time.Duration(config.EnvConfig.Jwt.RefreshTokenExpiresDays)),
		Path:     "/",
		Secure:   false,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	ctx.SetCookie(accessTokenCookie)
	ctx.SetCookie(refreshTokenCookie)

	return ctx.NoContent(http.StatusNoContent)
}

// @Description Обновление токена
// @Tags auth
// @Success 204
// @Router /api/auth/refresh [get]
func (h *AuthHandler) RefreshToken(ctx *echo.Context) error {

	userClaims := ctx.Get("user_claims").(*jwt.JwtClaims)

	tokensPairMap, err := h.authService.RefreshToken(context.Background(), userClaims.UserId, userClaims.Email, userClaims.Username)

	if err != nil {
		return http_errors.InternalServerError(ctx)
	}

	accessTokenCookie := &http.Cookie{
		Name:     "access_token",
		Value:    tokensPairMap["access_token"],
		Expires:  time.Now().Add(time.Hour * time.Duration(config.EnvConfig.Jwt.AccessTokenExpiresHours)),
		Path:     "/",
		Secure:   false,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	refreshTokenCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    tokensPairMap["refresh_token"],
		Expires:  time.Now().Add(time.Hour * time.Duration(config.EnvConfig.Jwt.AccessTokenExpiresHours)),
		Path:     "/",
		Secure:   false,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	ctx.SetCookie(accessTokenCookie)
	ctx.SetCookie(refreshTokenCookie)

	return ctx.NoContent(http.StatusNoContent)

}
