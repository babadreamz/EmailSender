package responses

type EmailResponse struct {
	To      string `json:"to"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
