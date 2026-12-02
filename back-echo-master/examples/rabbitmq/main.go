package main

import (
	"context"
	"fmt"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func closeConnection(conn *amqp.Connection) {
	if err := conn.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "close rabbitmq connection:", err)
	}
}

func closeChannel(ch *amqp.Channel) {
	if err := ch.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "close rabbitmq channel:", err)
	}
}

func main() {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		fmt.Println("set RABBITMQ_URL to run this example")
		return
	}

	conn, err := amqp.Dial(url)
	if err != nil {
		panic(err)
	}
	defer closeConnection(conn)

	ch, err := conn.Channel()
	if err != nil {
		panic(err)
	}
	defer closeChannel(ch)

	queue, err := ch.QueueDeclare("template.jobs", true, false, false, false, nil)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := ch.PublishWithContext(ctx, "", queue.Name, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        []byte(`{"job":"sync-example"}`),
	}); err != nil {
		panic(err)
	}

	fmt.Println("rabbitmq example published a message to", queue.Name)
}
