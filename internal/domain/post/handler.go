package post

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/pkg/jwt"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type PostHandler struct {
	postService PostService
}

func NewPostHandler(postService PostService) *PostHandler {
	return &PostHandler{postService: postService}
}

// @Tags posts
// @Param body body post.CreatePostRequestDto true "post create data"
// @Success 201 {object} post.PostResponseDto
// @Router /api/posts [post]
func (h *PostHandler) Create(ctx *echo.Context) error {

	dto := ctx.Get("dto").(*CreatePostRequestDto)

	userClaims := ctx.Get("user_claims").(*jwt.JwtClaims)

	authorId, _ := uuid.Parse(userClaims.UserId)

	post, err := h.postService.Create(context.Background(), authorId, dto.Content)

	if err != nil {
		switch {
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.JSON(http.StatusCreated, PostResponseDto{
		Id:        post.Id,
		Content:   post.Content,
		AuthorId:  post.AuthorId,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	})
}

// @Tags posts
// @Param id path string true "post id" format(uuid)
// @Success 200 {object} post.PostResponseDto
// @Router /api/posts/{id} [get]
func (h *PostHandler) GetById(ctx *echo.Context) error {

	piq := ctx.Param("id")

	postId, _ := uuid.Parse(piq)

	post, err := h.postService.GetById(context.Background(), postId)

	if err != nil {
		switch {
		case errors.Is(err, ErrPostNotFound):
			return http_errors.NotFound(ctx, ErrPostNotFound)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.JSON(http.StatusOK, PostResponseDto{
		Id:        post.Id,
		Content:   post.Content,
		AuthorId:  post.Id,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	})

}

// @Tags posts
// @Param authorId query string false "Id автора для фильтрации" format(uuid)
// @Success 200 {array} post.PostResponseDto
// @Router /api/posts [get]
func (h *PostHandler) GetAll(ctx *echo.Context) error {

	authorIdQuery := ctx.QueryParam("authorId")

	var filters PostFilters

	if authorIdQuery != "" {

		authorId, err := uuid.Parse(authorIdQuery)

		if err != nil {
			return http_errors.BadRequest(ctx, errors.New("invalid authorId"))
		}
		filters.AuthorId = &authorId

	}

	posts, err := h.postService.GetAll(context.Background(), filters)

	if err != nil {
		fmt.Println(err)
		switch {
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	postDtos := []PostResponseDto{}

	for _, post := range posts {
		postDtos = append(postDtos, PostResponseDto{
			Id:        post.Id,
			Content:   post.Content,
			AuthorId:  post.Id,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
		})
	}

	return ctx.JSON(http.StatusOK, postDtos)
}

// @Tags posts
// @Param id path string true "post id" format(uuid)
// @Param body body post.UpdatePostRequestDto true "update post data"
// @Success 200 {object} post.PostResponseDto
// @Router /api/posts/{id} [patch]
func (h *PostHandler) UpdateById(ctx *echo.Context) error {

	dto := ctx.Get("dto").(*UpdatePostRequestDto)

	postId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		return http_errors.BadRequest(ctx, errors.New("invalid postId"))
	}

	post, err := h.postService.UpdateById(context.Background(), postId, dto.Content)

	if err != nil {
		fmt.Println(err)
		switch {
		case errors.Is(err, ErrPostNotFound):
			return http_errors.BadRequest(ctx, ErrPostNotFound)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.JSON(http.StatusOK, PostResponseDto{
		Id:        post.Id,
		Content:   post.Content,
		AuthorId:  post.Id,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	})
}

// @Tags posts
// @Param id path string true "post id" format(uuid)
// @Success 204
// @Router /api/posts/{id} [delete]
func (h *PostHandler) DeleteById(ctx *echo.Context) error {

	postId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		return http_errors.BadRequest(ctx, errors.New("invalid postId"))
	}

	err = h.postService.DeleteById(context.Background(), postId)

	if err != nil {
		switch {
		case errors.Is(err, ErrPostNotFound):
			return http_errors.BadRequest(ctx, ErrPostNotFound)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.NoContent(http.StatusNoContent)
}
