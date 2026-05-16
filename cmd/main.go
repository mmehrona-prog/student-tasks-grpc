package main

import (
	"fmt"
	"net"

	"student-tasks/config"
	pb "student-tasks/genproto"
	"student-tasks/service"
	"student-tasks/storage"

	"google.golang.org/grpc"
)

func main() {

	cfg := config.Load()

	db, err := storage.ConnectDB(cfg)

	if err != nil {
		panic(err)
	}

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)

	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterTaskServiceServer(
		grpcServer,
		&service.TaskServer{
			DB: db,
		},
	)

	fmt.Println("gRPC server running on port", cfg.GRPCPort)

	err = grpcServer.Serve(lis)

	if err != nil {
		panic(err)
	}
}