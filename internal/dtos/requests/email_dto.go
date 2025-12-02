package requests

type EmailRequest struct {
	To      string `json:"to" binding:"required"`
	Subject string `json:"subject" binding:"required,min=0"`
	Body    string `json:"body" binding:"required"`
}
