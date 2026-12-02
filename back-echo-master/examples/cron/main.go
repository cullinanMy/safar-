package main

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	c := cron.New(cron.WithSeconds())
	_, err := c.AddFunc("*/10 * * * * *", func() {
		fmt.Println("cron example tick", time.Now().UTC().Format(time.RFC3339))
	})
	if err != nil {
		panic(err)
	}

	c.Start()
	defer c.Stop()

	time.Sleep(12 * time.Second)
}
