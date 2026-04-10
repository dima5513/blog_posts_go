package http_errors

import (
	"net/http"

	"github.com/dima5513/posts-blog/internal/shared/validators"
	"github.com/labstack/echo/v5"
)

func InternalServerError(ctx *echo.Context) error {
	return ctx.String(http.StatusInternalServerError, "internal server error")
}

func BadRequest(ctx *echo.Context, err error) error {
	return ctx.String(http.StatusBadRequest, err.Error())
}

func NotFound(ctx *echo.Context, err error) error {
	return ctx.String(http.StatusNotFound, err.Error())
}

func UnprocessableEntity(ctx *echo.Context, errs []validators.ValidationError) error {
	return ctx.JSON(http.StatusUnprocessableEntity, errs)
}

func Unauthorized(ctx *echo.Context) error {
	return ctx.String(http.StatusUnauthorized, "unauthorized")
}

func Forbidden(ctx *echo.Context) error {
	return ctx.String(http.StatusForbidden, "forbidden")
}
