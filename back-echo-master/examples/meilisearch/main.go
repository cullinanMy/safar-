package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func closeBody(resp *http.Response) {
	if err := resp.Body.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "close response body:", err)
	}
}

func main() {
	host := os.Getenv("MEILI_HOST")
	if host == "" {
		fmt.Println("set MEILI_HOST to run this example")
		return
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(host + "/health")
	if err != nil {
		panic(err)
	}
	defer closeBody(resp)

	fmt.Println("meilisearch example status:", resp.StatusCode)
}
