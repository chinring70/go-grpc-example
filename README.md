# go 语言简单的GRPC示例

## 编写 proto文件

- proto 文件中的注释会添加到生成的代码中

```proto
syntax = "proto3"; // syntax = "proto3"; 表示这是proto3的语法

package idl; // 定义包名

import "google/protobuf/timestamp.proto";

option go_package = "./idl/proto;proto"; // go_package 表示定义转换成go语言之后代码存放的位置与go语言开头的package名称,用;间隔

// 定义结构体, 字段无论大小写都会被转换成go语言中首字母大写的驼峰命名
message Student {
  // string 类型
  string name = 1;
  // 整数类型,支持int32和int64
  int32 age = 5;
  // 布尔类型
  bool Gender = 4;
  // 浮点数类型,转换成go语言后为float32类型
  float Height = 7;
  // 列表类型 repeated string 表示这是一个string列表[]string
  repeated string Locations = 8;
  // map类型, map[string]float32
  map<string, float> scores = 6;
  google.protobuf.Timestamp Brithday = 9;
}

message Request {
    string StudentID = 1;
}

// 定义接口
service StudentService {
  // 协议 函数名称 (入参类型) 返回 (返回类型)
  rpc GetStudentInfo (Request) returns (Student);
}

```

## 生成代码

```bash
protoc \
--go_out=. \
--go-grpc_out=. \
--proto_path=. \
-I="$(brew --prefix protobuf)/include" \
student.proto

```

- 参数解析:
  - `protoc`: Protocol Buffers 编译器
  - `--go_out`: 生成 protobuf 数据结构代码（pb.go）
  - `--go-grpc_out`: 生成 gRPC 服务端 + 客户端代码
  - `--proto_path`: 指定 .proto 文件的根路径
  - `-I`: 引入的proto文件路径(当前这个proto文件引入了另一个proto文件[import "google/protobuf/timestamp.proto";], 默认会自动引入安装目录下的include目录)
  - `student.proto`: proto 文件名称

## 编写服务端文件

- 参照 main.go 文件

## 编写客户端文件

- 参照 mian_test.go 文件
