package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	greetv1 "github.com/aalvaropc/grpc-demo/proto/greet/v1"
)

type greeterServer struct {
	greetv1.UnimplementedGreeterServiceServer
}

func (s *greeterServer) SayHello(ctx context.Context, req *greetv1.HelloRequest) (*greetv1.HelloResponse, error) {
	name := req.GetName()
	msg := fmt.Sprintf("Holaa %s, bienvenido a gRPC", name)

	return &greetv1.HelloResponse{
		Message: msg,
	}, nil
}

func (s *greeterServer) GreetManyTimes(req *greetv1.HelloRequest, stream greetv1.GreeterService_GreetManyTimesServer) error {
	name := req.GetName()

	for i := 1; i <= 5; i++ {
		resp := &greetv1.HelloResponse{
			Message: fmt.Sprintf("[%d] Hola %s desde el stream", i, name),
		}

		if err := stream.Send(resp); err != nil {
			return err
		}

		time.Sleep(500 * time.Millisecond)
	}

	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("no se pudo abrir el puerto: %v", err)
	}

	grpcServer := grpc.NewServer()

	greetv1.RegisterGreeterServiceServer(grpcServer, &greeterServer{})

	reflection.Register(grpcServer)

	log.Println("Servidor gRPC escuchando en :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("error al servir gRPC: %v", err)
	}
}
