package workers

import (
	"EmailSender/internal/data/models"
	"EmailSender/internal/data/repositories"
	"EmailSender/internal/infrastructure/rabbitmq"
	"log"
	"os"
	"strconv"
	"time"

	"gopkg.in/gomail.v2"
)

func StartEmailConsumer(rabbit *rabbitmq.RabbitClient, repo repositories.EmailRepository) {
	msgs, err := rabbit.Channel.Consume(
		"email_queue",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Failed to register a consumer", err)
	}
	go func() {
		log.Println("Worker started, waiting for emails")
		for d := range msgs {
			emailIdString := string(d.Body)
			log.Printf("Email received for email %s", emailIdString)
			intId, _ := strconv.Atoi(emailIdString)
			emailId := uint(intId)
			emailEntity, err := repo.FindById(emailId)
			if err != nil {
				log.Printf("Error: Could not find email ID %d in DB. Acking to discard", emailId)
				d.Ack(false)
				continue
			}
			sendErr := sendViaBrevo(emailEntity)
			if sendErr != nil {
				if emailEntity.RetryCount < 3 {
					log.Printf("Failed. Retrying... (%d/3)", emailEntity.RetryCount+1)
					repo.IncrementRetryCount(emailId)
					time.Sleep(time.Second * 3)
					d.Nack(false, true)
				} else {
					log.Printf("Max retries reached for Email ID %d. Marking FAILED.", emailId)
					repo.UpdateStatus(emailId, "FAILED")
					d.Ack(false)
				}
				//d.Nack(false, true) To retry
			} else {
				log.Printf("Email sent to %s", emailEntity.To)
				repo.UpdateStatus(emailId, "SENT")
				d.Ack(false)
			}
		}
	}()
}

func sendViaBrevo(email *models.Email) error {
	host := os.Getenv("SMTP_HOST")
	portStr := os.Getenv("SMTP_PORT")
	user := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASSWORD")
	sender := os.Getenv("SENDER_EMAIL")

	port, _ := strconv.Atoi(portStr)
	message := gomail.NewMessage()
	message.SetHeader("From", sender)
	message.SetHeader("To", email.To)
	message.SetHeader("Subject", email.Subject)
	message.SetBody("text/html", email.Body)
	dialer := gomail.NewDialer(host, port, user, password)
	return dialer.DialAndSend(message)
}
