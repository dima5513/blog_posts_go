package types

type PaginatedItemsResult[T any] struct {
	Items []T
	Total int
}

type PaginatedParams struct {
	Offset int
	Limit  int
}

func NewPaginatedParams(page, limit int) *PaginatedParams {
	return &PaginatedParams{
		Offset: page*limit - limit,
		Limit:  limit,
	}
}
