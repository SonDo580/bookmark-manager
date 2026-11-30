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
