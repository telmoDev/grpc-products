package main

import (
	"context"
	"log"
	"net"

	pb "github.com/telmoDev/grpc-products/gen/products/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("error iniciando servidor:", err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)

	pb.RegisterProductServiceServer(grpcServer, newProductServer())

	reflection.Register(grpcServer)

	log.Println("Servidor grpc corriendo en :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	log.Printf("-> %s", info.FullMethod)
	resp, err := handler(ctx, req)
	if err != nil {
		log.Printf("x %s: %v", info.FullMethod, err)
	} else {
		log.Printf("check: %s", info.FullMethod)
	}

	return resp, err
}
