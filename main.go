package main

import (
	"context"
	"errors"
	"log"
	"net"

	"github.com/chinring70/go-grpc-example/idl/proto"

	grpc "google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GetStudent 模拟数据
func GetStudent(studentID string) *proto.Student {
	return &proto.Student{
		Name:      "test",
		Age:       18,
		Gender:    false,
		Height:    180.0,
		Locations: []string{"上海"},
		Scores:    map[string]float32{"数学": 88.8},
		Birthday:  timestamppb.Now(),
	}
}

type StudentService struct {
	// 新版本结构体必须嵌入(protobuf生成的接口默认实现)
	proto.UnimplementedStudentServiceServer
}

// GetStudentInfo 需要实现 proto 文件中定义的接口
func (s *StudentService) GetStudentInfo(ctx context.Context, req *proto.Request) (*proto.Student, error) {

	defer func() {
		if err := recover(); err != nil {
			log.Printf("internal error to execute GetStudentInfo %v", err)
		}
	}()

	if len(req.StudentID) == 0 {
		return nil, errors.New("student_id is empty")
	}

	student := GetStudent(req.StudentID)

	return student, nil
}

// func (s *StudentService) mustEmbedUnimplementedStudentServiceServer() {}

func main() {
	list, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Panic(err)
	}

	server := grpc.NewServer()
	// 注册服务
	proto.RegisterStudentServiceServer(server, new(StudentService))
	log.Println("start server")
	if err := server.Serve(list); err != nil {
		log.Panic(err)
	}
}
