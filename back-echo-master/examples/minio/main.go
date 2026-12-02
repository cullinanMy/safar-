package main

import (
	"context"
	"fmt"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		fmt.Println("set MINIO_ENDPOINT to run this example")
		return
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY_ID"), os.Getenv("MINIO_SECRET_ACCESS_KEY"), ""),
		Secure: false,
	})
	if err != nil {
		panic(err)
	}

	buckets, err := client.ListBuckets(context.Background())
	if err != nil {
		panic(err)
	}

	fmt.Println("minio example buckets:", len(buckets))
}
