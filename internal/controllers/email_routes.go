package controllers

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine, emailController *EmailController) {
	api := router.Group("/api")
	{
		api.POST("/email/send", emailController.SendEmail)
	}
}
