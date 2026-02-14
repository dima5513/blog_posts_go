package middleware

import (
	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/labstack/echo/v5"
)

func AuthRefreshGuard(jwtService jwt.JwtService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {

			token, err := c.Cookie("refresh_token")

			if token == nil || err != nil {
				return http_errors.Unauthorized(c)
			}

			claims, err := jwtService.VerifyRefreshToken(token.Value)

			if err != nil {
				return http_errors.Unauthorized(c)
			}

			c.Set("user_claims", claims)

			return next(c)

		}
	}
}
