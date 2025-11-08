package main

import (
	"context"
	"log"
	"net"

	pb "github.com/irsalhamdi/grpcserver/proto"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedGreeterServer
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Halo, " + req.Name}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})
	log.Println("gRPC server is running on port :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
