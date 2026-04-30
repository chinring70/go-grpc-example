package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/chinring70/go-grpc-example/idl/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestGetStudentInfo(t *testing.T) {
	// grpc.Dial("127.0.0.1:8080", grpc.WithInsecure())
	conn, err := grpc.NewClient("127.0.0.1:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("error to connect server: %v", err)
	}

	defer func() {
		if err := conn.Close(); err != nil {
			t.Fatalf("error to close connect: %v", err)
		}
	}()

	cli := proto.NewStudentServiceClient(conn)
	response, err := cli.GetStudentInfo(context.TODO(), &proto.Request{StudentID: "1"})
	if err != nil {
		t.Fatalf("error to GetStudentInfo: %v", err)
	}
	fmt.Println(response)
}
