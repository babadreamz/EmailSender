package services

import (
	"EmailSender/internal/data/repositories"
	"EmailSender/internal/dtos/requests"
	"EmailSender/internal/dtos/responses"
	"EmailSender/internal/errors"
	"EmailSender/internal/infrastructure/rabbitmq"
	"EmailSender/internal/mappers"
	"strconv"
)

type EmailService interface {
	SendEmail(request requests.EmailRequest) (responses.EmailResponse, error)
}
type emailService struct {
	emailRepository repositories.EmailRepository
	rabbitClient    *rabbitmq.RabbitClient
}

func NewEmailService(repo repositories.EmailRepository, rabbit *rabbitmq.RabbitClient) EmailService {
	return &emailService{
		emailRepository: repo,
		rabbitClient:    rabbit,
	}
}
func (service *emailService) SendEmail(request requests.EmailRequest) (responses.EmailResponse, error) {
	if request.To == "blocked@example.com" {
		return responses.EmailResponse{}, errors.NewBadRequest("blocked email")
	}
	emailEntity := mappers.ToEmailEntity(request)
	emailEntity.Status = "PENDING"
	savedEmail, err := service.emailRepository.Save(emailEntity)
	if err != nil {
		return responses.EmailResponse{}, errors.NewInternalServerError("Database error")
	}
	idString := strconv.Itoa(int(savedEmail.ID))
	err = service.rabbitClient.Publish([]byte(idString))
	if err != nil {
		return responses.EmailResponse{}, errors.NewInternalServerError("Failed to queue email")
	}
	response := responses.EmailResponse{
		To:      savedEmail.To,
		Status:  "QUEUED",
		Message: "Email has been queued and is being processed",
	}
	return response, nil
}
