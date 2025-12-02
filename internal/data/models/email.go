package models

import "time"

type Email struct {
	ID         uint      `json:"id"`
	To         string    `json:"to"`
	Subject    string    `json:"subject"`
	Body       string    `json:"body"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	RetryCount int       `json:"retry_count" gorm:"default:0"`
}
