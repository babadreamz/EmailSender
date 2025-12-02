package mappers

import (
	"EmailSender/internal/data/models"
	"EmailSender/internal/dtos/requests"
	"EmailSender/internal/dtos/responses"
	"time"
)

func ToEmailEntity(request requests.EmailRequest) models.Email {
	return models.Email{
		To:        request.To,
		Subject:   request.Subject,
		Body:      request.Body,
		Status:    "PENDING",
		CreatedAt: time.Now(),
	}
}
func ToEmailResponse(email models.Email) responses.EmailResponse {
	return responses.EmailResponse{
		To:     email.To,
		Status: email.Status,
	}
}
