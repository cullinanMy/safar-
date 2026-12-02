package main

import (
	"context"
	"fmt"
	"os"

	goredis "github.com/redis/go-redis/v9"
)

func main() {
	addr := os.Getenv("REDIS_ADDRESS")
	if addr == "" {
		fmt.Println("set REDIS_ADDRESS to run this example")
		return
	}

	client := goredis.NewClient(&goredis.Options{Addr: addr})
	if err := client.Ping(context.Background()).Err(); err != nil {
		panic(err)
	}

	fmt.Println("redis example ping ok")
}
