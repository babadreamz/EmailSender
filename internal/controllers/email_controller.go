package controllers

import (
	"EmailSender/internal/dtos/requests"
	"EmailSender/internal/errors"
	"EmailSender/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EmailController struct {
	emailService services.EmailService
}

func NewEmailController(emailService services.EmailService) *EmailController {
	return &EmailController{emailService: emailService}
}
func (controller *EmailController) SendEmail(context *gin.Context) {
	var request requests.EmailRequest
	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	response, err := controller.emailService.SendEmail(request)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			context.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	context.JSON(http.StatusOK, response)
}
