package main

import (
	"context"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	greetv1 "github.com/aalvaropc/grpc-demo/proto/greet/v1"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("no se pudo crear el cliente gRPC: %v", err)
	}
	defer conn.Close()

	client := greetv1.NewGreeterServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	unaryResp, err := client.SayHello(ctx, &greetv1.HelloRequest{
		Name: "Alvaro",
	})
	if err != nil {
		log.Fatalf("error en SayHello: %v", err)
	}
	log.Printf("Respuesta unary: %s\n", unaryResp.GetMessage())

	streamCtx, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()

	stream, err := client.GreetManyTimes(streamCtx, &greetv1.HelloRequest{
		Name: "Alvaro",
	})
	if err != nil {
		log.Fatalf("error en GreetManyTimes: %v", err)
	}

	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("error recibiendo stream: %v", err)
		}
		log.Printf("Stream: %s\n", msg.GetMessage())
	}
}
