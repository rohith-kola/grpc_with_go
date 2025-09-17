package server

import (
	"context"
	"log"

	pb "github.com/rohith-kola/grpc_with_go/api/pb"
)

type TodoServer struct {
	pb.UnimplementedTodoServer
	todos []*pb.TodoItem
}

func (s *TodoServer) CreateTodo(ctx context.Context, req *pb.TodoItem) (*pb.TodoItem, error) {
	s.todos = append(s.todos, req)
	log.Println("Created todo: ", req)
	return req, nil
}

func (s *TodoServer) ReadTodos(ctx context.Context, req *pb.NoParams) (*pb.TodoItems, error) {
	return &pb.TodoItems{Items: s.todos}, nil
}
