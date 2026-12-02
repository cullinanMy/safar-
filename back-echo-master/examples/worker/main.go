package main

import (
	"fmt"
	"time"
)

type Job struct {
	Name string
}

func main() {
	jobs := make(chan Job, 2)

	go func() {
		for job := range jobs {
			fmt.Println("worker handled job:", job.Name)
		}
	}()

	jobs <- Job{Name: "send-email"}
	jobs <- Job{Name: "rebuild-index"}

	time.Sleep(500 * time.Millisecond)
	close(jobs)
}
