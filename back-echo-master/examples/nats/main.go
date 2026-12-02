package main

import (
	"fmt"
	"os"

	"github.com/nats-io/nats.go"
)

func main() {
	url := os.Getenv("NATS_URL")
	if url == "" {
		fmt.Println("set NATS_URL to run this example")
		return
	}

	nc, err := nats.Connect(url)
	if err != nil {
		panic(err)
	}
	defer nc.Close()

	if err := nc.Publish("template.jobs", []byte(`{"job":"index-documents"}`)); err != nil {
		panic(err)
	}

	fmt.Println("nats example published a message")
}
