package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/rohith-kola/grpc_with_go/api/pb"
)

func main() {
	log.Println("Starting gRPC client")

	// Dial the todo gRPC server
	conn, err := grpc.NewClient("localhost:7979", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Failed to dial: ", err)
	}
	defer conn.Close()

	client := pb.NewTodoClient(conn)

	// Create a todo
	if err := createTodo(client, 1, "Finish gRPC client setup"); err != nil {
		log.Fatal("createTodo error: ", err)
	}

	// Read todos
	if err := readTodos(client); err != nil {
		log.Fatal("readTodos error: ", err)
	}
	log.Println("Closing connection with server")
}

func createTodo(client pb.TodoClient, id int32, text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req := &pb.TodoItem{
		Id:   id,
		Text: text,
	}

	res, err := client.CreateTodo(ctx, req)
	if err != nil {
		return err
	}

	log.Printf("Created: id=%d text=%s", res.Id, res.Text)
	return nil
}

func readTodos(client pb.TodoClient) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := client.ReadTodos(ctx, &pb.NoParams{})
	if err != nil {
		return err
	}

	log.Println("Todos list:")
	for _, t := range res.Items {
		log.Printf("-> id=%d text=%s", t.Id, t.Text)
	}
	return nil
}
