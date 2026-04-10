package middleware

import (
	"context"
	"errors"

	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func CheckOwner(
	ownerResolver func(ctx context.Context, id uuid.UUID) (uuid.UUID, error),
) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {

			claims, ok := c.Get("user_claims").(*jwt.JwtClaims)

			if !ok {
				return http_errors.Unauthorized(c)
			}

			resourceId, err := uuid.Parse(c.Param("id"))

			if err != nil {
				return http_errors.NotFound(c, errors.New("resource not found"))
			}

			ownerId, err := ownerResolver(c.Request().Context(), resourceId)

			if ownerId.String() != claims.UserId {
				return http_errors.Forbidden(c)
			}

			return next(c)
		}
	}
}
