package post

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/dima5513/posts-blog/internal/shared/http_errors"
	"github.com/dima5513/posts-blog/internal/shared/types"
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
		case errors.Is(err, ErrNotFound):
			return http_errors.NotFound(ctx, ErrNotFound)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.JSON(http.StatusOK, PostResponseDto{
		Id:        post.Id,
		Content:   post.Content,
		AuthorId:  post.AuthorId,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	})

}

// @Tags posts
// @Param page query int true "Страница"
// @Param limit query int true "Количество"
// @Success 200 {object} post.PaginatedPostsResponse
// @Router /api/posts [get]
func (h *PostHandler) GetAll(ctx *echo.Context) error {

	authorIdQuery := ctx.QueryParam("authorId")
	pageParam := ctx.QueryParam("page")
	limitParam := ctx.QueryParam("limit")

	var filters PostFilters

	if authorIdQuery != "" {

		authorId, err := uuid.Parse(authorIdQuery)

		if err != nil {
			return http_errors.BadRequest(ctx, errors.New("invalid authorId"))
		}
		filters.AuthorId = &authorId

	}

	var paginatedParams *types.PaginatedParams
	if pageParam != "" && limitParam != "" {

		page, pageParamErr := strconv.Atoi(pageParam)
		if pageParamErr != nil {
			return http_errors.BadRequest(ctx, errors.New("page type invalid"))
		}
		limit, limitParamErr := strconv.Atoi(limitParam)
		if limitParamErr != nil {
			return http_errors.BadRequest(ctx, errors.New("limit type invalid"))
		}

		paginatedParams = types.NewPaginatedParams(page, limit)
	}

	paginatedPostsResult, err := h.postService.GetManyPaginated(context.Background(), paginatedParams)

	if err != nil {
		switch {
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	var paginatedResult PaginatedPostsResponse
	paginatedResult.Total = paginatedPostsResult.Total

	for i := range paginatedPostsResult.Items {

		post := paginatedPostsResult.Items[i]

		paginatedResult.Items = append(paginatedResult.Items, PostResponseDto{
			Id:        post.Id,
			Content:   post.Content,
			AuthorId:  post.AuthorId,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
		})
	}

	return ctx.JSON(http.StatusOK, paginatedResult)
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
		case errors.Is(err, ErrNotFound):
			return http_errors.BadRequest(ctx, ErrNotFound)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.JSON(http.StatusOK, PostResponseDto{
		Id:        post.Id,
		Content:   post.Content,
		AuthorId:  post.AuthorId,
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
		case errors.Is(err, ErrNotFound):
			return http_errors.BadRequest(ctx, ErrNotFound)
		default:
			return http_errors.InternalServerError(ctx)
		}
	}

	return ctx.NoContent(http.StatusNoContent)
}
