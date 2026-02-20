package middleware

import (
	"errors"

	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/internal/shared/validators"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

func ValidateDto[T any](next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {

		var dto T

		if err := c.Bind(&dto); err != nil {
			return http_errors.BadRequest(c, errors.New("invalid json"))
		}

		var err validator.ValidationErrors

		if ok := errors.As(c.Validate(&dto), &err); ok {
			return http_errors.UnprocessableEntity(c, validators.FormatValidationErrors(err))
		}

		c.Set("dto", &dto)

		return next(c)
	}
}
