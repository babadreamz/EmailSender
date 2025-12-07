package rabbitmq

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitClient struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func Connect() (*RabbitClient, error) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	_, err = channel.QueueDeclare(
		"email_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}
	log.Println("Connected to RabbitMQ and queue 'email_queue' is ready")
	return &RabbitClient{conn, channel}, nil
}
func (rabbitClient *RabbitClient) Publish(body []byte) error {
	return rabbitClient.Channel.Publish(
		"",
		"email_queue",
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        body,
		},
	)
}
func (rabbitClient *RabbitClient) Close() {
	if rabbitClient.Channel != nil {
		rabbitClient.Channel.Close()
	}
	if rabbitClient.Conn != nil {
		rabbitClient.Conn.Close()
	}
}
