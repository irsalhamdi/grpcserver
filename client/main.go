package main

import (
	"context"
	"log"
	"time"

	pb "github.com/irsalhamdi/grpcserver/proto"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	c := pb.NewGreeterClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := c.SayHello(ctx, &pb.HelloRequest{Name: "Irsal"})
	if err != nil {
		log.Fatalf("error RPC: %v", err)
	}
	log.Printf("Reply: %s", resp.Message)
}
