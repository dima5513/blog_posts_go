package dto

type PaginatedResultDTO[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

type PaginationParamsDTO struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}
