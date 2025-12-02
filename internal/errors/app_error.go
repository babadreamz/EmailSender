package errors

import "net/http"

type AppError struct {
	Code int	`json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewBadRequest(message string) *AppError  {
	return &AppError{Code: http.StatusBadRequest, Message: message}
}
func NewInternalServerError(message string)	*AppError  {
	return &AppError{Code: http.StatusInternalServerError, Message: message}
}
