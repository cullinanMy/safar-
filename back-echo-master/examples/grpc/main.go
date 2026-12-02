package main

import (
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	lis, err := net.Listen("tcp", ":9091")
	if err != nil {
		panic(err)
	}

	server := grpc.NewServer()
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("grpc-example", healthpb.HealthCheckResponse_SERVING)

	fmt.Println("grpc example listening on :9091")
	if err := server.Serve(lis); err != nil {
		panic(err)
	}
}
