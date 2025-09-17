package main

import (
	"log"
	"net"

	pb "github.com/rohith-kola/grpc_with_go/api/pb"
	server "github.com/rohith-kola/grpc_with_go/server"
	"google.golang.org/grpc"
)

func main() {

	log.Println("This is a gRPC server")

	lis, err := net.Listen("tcp", "localhost:7979")
	if err != nil {
		log.Fatal("Failed to listen: ", err)
	}

	var opts []grpc.ServerOption

	grpcServer := grpc.NewServer(opts...)
	pb.RegisterTodoServer(grpcServer, &server.TodoServer{})
	err = grpcServer.Serve(lis)
	if err != nil {
		log.Fatal("Failed to serve: ", err)
	}
}
