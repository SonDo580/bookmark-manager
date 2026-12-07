package dto

type MessageResponse struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	MessageResponse
	Details any `json:"details,omitempty"`
}

type DataResponse[T any] struct {
	MessageResponse
	Data T `json:"data"`
}

type PaginationQueryParams struct {
	Page  int `form:"page" binding:"required,min=1"`
	Limit int `form:"limit" binding:"required,min=1,max=100"`
}

func (p PaginationQueryParams) Offset() int {
	return (p.Page - 1) * p.Limit
}

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type PaginationResponse[T any] struct {
	DataResponse[T]
	Pagination Pagination `json:"pagination"`
}
